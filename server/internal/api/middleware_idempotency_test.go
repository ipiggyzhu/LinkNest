package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ipiggyzhu/linknest/server/internal/store"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
)

type fakeIdempotencyDB struct {
	mu             sync.Mutex
	entries        map[string]db.IdempotencyKey
	reserveErr     error
	queryErr       error
	completeErr    error
	releaseErr     error
	releaseErrOnce bool
}

func newFakeIdempotencyDB() *fakeIdempotencyDB {
	return &fakeIdempotencyDB{entries: make(map[string]db.IdempotencyKey)}
}

func idempotencyMapKey(subject, key string) string { return subject + "\x00" + key }

func (f *fakeIdempotencyDB) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case strings.Contains(query, "INSERT INTO idempotency_keys"):
		if f.reserveErr != nil {
			return pgconn.CommandTag{}, f.reserveErr
		}
		k := idempotencyMapKey(args[0].(string), args[1].(string))
		if _, exists := f.entries[k]; exists {
			return pgconn.NewCommandTag("INSERT 0 0"), nil
		}
		f.entries[k] = db.IdempotencyKey{Subject: args[0].(string), Key: args[1].(string), RequestHash: append([]byte(nil), args[2].([]byte)...),
			StatusCode: 0, Response: json.RawMessage(`{}`), CreatedAt: time.Now()}
		return pgconn.NewCommandTag("INSERT 0 1"), nil
	case strings.Contains(query, "UPDATE idempotency_keys"):
		if f.completeErr != nil {
			return pgconn.CommandTag{}, f.completeErr
		}
		k := idempotencyMapKey(args[0].(string), args[1].(string))
		entry, exists := f.entries[k]
		if !exists || entry.StatusCode != 0 {
			return pgconn.NewCommandTag("UPDATE 0"), nil
		}
		entry.StatusCode = args[2].(int32)
		entry.Response = append(json.RawMessage(nil), args[3].(json.RawMessage)...)
		f.entries[k] = entry
		return pgconn.NewCommandTag("UPDATE 1"), nil
	case strings.Contains(query, "DELETE FROM idempotency_keys"):
		if f.releaseErr != nil {
			err := f.releaseErr
			if f.releaseErrOnce {
				f.releaseErr = nil
				f.releaseErrOnce = false
			}
			return pgconn.CommandTag{}, err
		}
		k := idempotencyMapKey(args[0].(string), args[1].(string))
		if entry, ok := f.entries[k]; ok && entry.StatusCode == 0 {
			delete(f.entries, k)
			return pgconn.NewCommandTag("DELETE 1"), nil
		}
		return pgconn.NewCommandTag("DELETE 0"), nil
	default:
		return pgconn.CommandTag{}, errors.New("unexpected Exec query")
	}
}

func (f *fakeIdempotencyDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query")
}

func (f *fakeIdempotencyDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	if !strings.Contains(query, "FROM idempotency_keys") {
		return fakeIdempotencyRow{err: errors.New("unexpected QueryRow query")}
	}
	f.mu.Lock()
	if f.queryErr != nil {
		err := f.queryErr
		f.mu.Unlock()
		return fakeIdempotencyRow{err: err}
	}
	entry, ok := f.entries[idempotencyMapKey(args[0].(string), args[1].(string))]
	f.mu.Unlock()
	if !ok {
		return fakeIdempotencyRow{err: pgx.ErrNoRows}
	}
	return fakeIdempotencyRow{entry: entry}
}

type fakeIdempotencyRow struct {
	entry db.IdempotencyKey
	err   error
}

func (r fakeIdempotencyRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*dest[0].(*string) = r.entry.Subject
	*dest[1].(*string) = r.entry.Key
	*dest[2].(*[]byte) = append([]byte(nil), r.entry.RequestHash...)
	*dest[3].(*int32) = r.entry.StatusCode
	*dest[4].(*json.RawMessage) = append(json.RawMessage(nil), r.entry.Response...)
	*dest[5].(*time.Time) = r.entry.CreatedAt
	return nil
}

func idempotencyTestServer(t *testing.T, fake *fakeIdempotencyDB, handler gin.HandlerFunc) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	s := &Server{d: Deps{Store: &store.Store{Queries: db.New(fake)}}}
	e := gin.New()
	e.Use(gin.RecoveryWithWriter(io.Discard))
	e.Use(func(c *gin.Context) {
		c.Set(ctxPrincipal, principal{kind: "operator", operator: db.Operator{ID: 7}})
		c.Next()
	})
	e.POST("/write", s.idempotent, handler)
	return e
}

func sendIdempotentRequest(e http.Handler, target string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(`{"value":1}`))
	r.Header.Set("Idempotency-Key", "same-key")
	w := httptest.NewRecorder()
	e.ServeHTTP(w, r)
	return w
}

func sendIdempotentRequestWithKey(e http.Handler, target, key string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(`{"value":1}`))
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	w := httptest.NewRecorder()
	e.ServeHTTP(w, r)
	return w
}

func TestIdempotencyKeyIncludesQuery(t *testing.T) {
	fake := newFakeIdempotencyDB()
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		calls.Add(1)
		c.JSON(http.StatusOK, gin.H{"result": c.Query("dry_run")})
	})

	first := sendIdempotentRequest(e, "/write?dry_run=true")
	second := sendIdempotentRequest(e, "/write?dry_run=false")
	if first.Code != http.StatusOK {
		t.Fatalf("first request status %d, want 200", first.Code)
	}
	if second.Code != http.StatusUnprocessableEntity {
		t.Fatalf("second request status %d, want 422, body %s", second.Code, second.Body.String())
	}
	if calls.Load() != 1 {
		t.Fatalf("handler called %d times, want 1", calls.Load())
	}
}

func TestIdempotencyCompletedRequestReplaysOriginalResponse(t *testing.T) {
	fake := newFakeIdempotencyDB()
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		calls.Add(1)
		c.JSON(http.StatusCreated, gin.H{"result": "created"})
	})

	first := sendIdempotentRequest(e, "/write")
	second := sendIdempotentRequest(e, "/write")
	if first.Code != http.StatusCreated || second.Code != first.Code {
		t.Fatalf("statuses first=%d second=%d, want both 201", first.Code, second.Code)
	}
	if second.Header().Get("Idempotent-Replayed") != "true" || second.Body.String() != first.Body.String() {
		t.Fatalf("replay mismatch: first=%s second=%s headers=%v", first.Body.String(), second.Body.String(), second.Header())
	}
	if calls.Load() != 1 {
		t.Fatalf("handler called %d times, want 1", calls.Load())
	}
}

func TestIdempotencyDoesNotCacheServerErrors(t *testing.T) {
	fake := newFakeIdempotencyDB()
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		if calls.Add(1) == 1 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "temporary"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	first := sendIdempotentRequest(e, "/write")
	second := sendIdempotentRequest(e, "/write")
	if first.Code != http.StatusInternalServerError || second.Code != http.StatusOK || calls.Load() != 2 {
		t.Fatalf("statuses first=%d second=%d calls=%d, want 500 then 200 and two calls", first.Code, second.Code, calls.Load())
	}
}

func TestIdempotencyReleasesUnreplayableResponses(t *testing.T) {
	for _, tc := range []struct {
		name string
		body bool
	}{
		{name: "empty"},
		{name: "non-json", body: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := newFakeIdempotencyDB()
			var calls atomic.Int32
			e := idempotencyTestServer(t, fake, func(c *gin.Context) {
				calls.Add(1)
				if tc.body {
					c.Data(http.StatusOK, "text/plain", []byte("done"))
				} else {
					c.Status(http.StatusNoContent)
				}
			})
			first := sendIdempotentRequest(e, "/write")
			second := sendIdempotentRequest(e, "/write")
			if first.Code != second.Code || calls.Load() != 2 {
				t.Fatalf("statuses first=%d second=%d calls=%d, expected both requests to execute", first.Code, second.Code, calls.Load())
			}
		})
	}
}

func TestIdempotencyRejectsMissingAndLongKeys(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  string
		want int
	}{
		{name: "missing", want: http.StatusBadRequest},
		{name: "too long", key: strings.Repeat("x", 201), want: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := newFakeIdempotencyDB()
			var calls atomic.Int32
			e := idempotencyTestServer(t, fake, func(c *gin.Context) {
				calls.Add(1)
				c.JSON(http.StatusOK, gin.H{"ok": true})
			})
			got := sendIdempotentRequestWithKey(e, "/write", tc.key)
			if got.Code != tc.want || calls.Load() != 0 {
				t.Fatalf("status=%d calls=%d, want status=%d and no handler call", got.Code, calls.Load(), tc.want)
			}
		})
	}
}

func TestIdempotencyReservationFailureDoesNotRunHandler(t *testing.T) {
	fake := newFakeIdempotencyDB()
	fake.reserveErr = errors.New("database unavailable")
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		calls.Add(1)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	got := sendIdempotentRequest(e, "/write")
	if got.Code != http.StatusInternalServerError || calls.Load() != 0 {
		t.Fatalf("status=%d calls=%d, want 500 and no handler call", got.Code, calls.Load())
	}
}

func TestIdempotencyExistingKeyReadFailureDoesNotRunHandler(t *testing.T) {
	fake := newFakeIdempotencyDB()
	fake.entries[idempotencyMapKey("operator:7", "same-key")] = db.IdempotencyKey{
		Subject: "operator:7", Key: "same-key", RequestHash: idempotencyRequestHash(http.MethodPost, "/write", "", []byte(`{"value":1}`)), StatusCode: 0,
	}
	fake.queryErr = errors.New("database unavailable")
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		calls.Add(1)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	got := sendIdempotentRequest(e, "/write")
	if got.Code != http.StatusInternalServerError || calls.Load() != 0 {
		t.Fatalf("status=%d calls=%d, want 500 and no handler call", got.Code, calls.Load())
	}
}

func TestIdempotencyCompletionFailureRetainsReservation(t *testing.T) {
	fake := newFakeIdempotencyDB()
	fake.completeErr = errors.New("database unavailable")
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		calls.Add(1)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	got := sendIdempotentRequest(e, "/write")
	if got.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d, want 500 after completion failure: %s", got.Code, got.Body.String())
	}
	fake.completeErr = nil
	retry := sendIdempotentRequest(e, "/write")
	if retry.Code != http.StatusConflict || calls.Load() != 1 {
		t.Fatalf("retry status=%d calls=%d, want 409 after one handler call", retry.Code, calls.Load())
	}
}

func TestIdempotencyMissingReservationDuringCompletionReturnsServerError(t *testing.T) {
	fake := newFakeIdempotencyDB()
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		if calls.Add(1) == 1 {
			fake.mu.Lock()
			delete(fake.entries, idempotencyMapKey("operator:7", "same-key"))
			fake.mu.Unlock()
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	first := sendIdempotentRequest(e, "/write")
	second := sendIdempotentRequest(e, "/write")
	if first.Code != http.StatusInternalServerError || second.Code != http.StatusOK || calls.Load() != 2 {
		t.Fatalf("statuses first=%d second=%d calls=%d, want 500 then 200 with two handler calls", first.Code, second.Code, calls.Load())
	}
}

func TestIdempotencyRetriesReservationReleaseAfterTransientFailure(t *testing.T) {
	fake := newFakeIdempotencyDB()
	fake.releaseErr = errors.New("database unavailable")
	fake.releaseErrOnce = true
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		calls.Add(1)
		c.Status(http.StatusNoContent)
	})

	first := sendIdempotentRequest(e, "/write")
	second := sendIdempotentRequest(e, "/write")
	if first.Code != http.StatusInternalServerError || second.Code != http.StatusNoContent || calls.Load() != 2 {
		t.Fatalf("statuses first=%d second=%d calls=%d, want 500 then 204 with two handler calls", first.Code, second.Code, calls.Load())
	}
}

func TestIdempotencyReleasesReservationAfterHandlerPanic(t *testing.T) {
	fake := newFakeIdempotencyDB()
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		if calls.Add(1) == 1 {
			panic("temporary handler failure")
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	first := sendIdempotentRequest(e, "/write")
	second := sendIdempotentRequest(e, "/write")
	if first.Code != http.StatusInternalServerError || second.Code != http.StatusOK || calls.Load() != 2 {
		t.Fatalf("statuses first=%d second=%d calls=%d, want 500 then 200 with two handler calls", first.Code, second.Code, calls.Load())
	}
}

func TestIdempotencyBodyReadFailureDoesNotRunHandler(t *testing.T) {
	fake := newFakeIdempotencyDB()
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		calls.Add(1)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	r := httptest.NewRequest(http.MethodPost, "/write", nil)
	r.Header.Set("Idempotency-Key", "same-key")
	r.Body = errorReadCloser{}
	w := httptest.NewRecorder()
	e.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest || calls.Load() != 0 {
		t.Fatalf("status=%d calls=%d, want 400 and no handler call", w.Code, calls.Load())
	}
}

type errorReadCloser struct{}

func (errorReadCloser) Read([]byte) (int, error) { return 0, errors.New("body read failed") }
func (errorReadCloser) Close() error             { return nil }

func TestIdempotencyConcurrentSameKeyRunsHandlerOnce(t *testing.T) {
	fake := newFakeIdempotencyDB()
	entered := make(chan struct{})
	release := make(chan struct{})
	firstDone := make(chan *httptest.ResponseRecorder, 1)
	secondDone := make(chan *httptest.ResponseRecorder, 1)
	var calls atomic.Int32
	e := idempotencyTestServer(t, fake, func(c *gin.Context) {
		if calls.Add(1) == 1 {
			close(entered)
		}
		<-release
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	go func() { firstDone <- sendIdempotentRequest(e, "/write") }()
	<-entered
	go func() { secondDone <- sendIdempotentRequest(e, "/write") }()

	var second *httptest.ResponseRecorder
	select {
	case second = <-secondDone:
	case <-time.After(time.Second):
		close(release)
		<-firstDone
		t.Fatal("duplicate request remained in the handler instead of returning an in-progress response")
	}
	close(release)
	first := <-firstDone
	if first.Code != http.StatusOK {
		t.Fatalf("first request status %d, want 200", first.Code)
	}
	if second.Code != http.StatusConflict {
		t.Fatalf("concurrent duplicate status %d, want 409, body %s", second.Code, second.Body.String())
	}
	if calls.Load() != 1 {
		t.Fatalf("handler called %d times, want 1", calls.Load())
	}
}
