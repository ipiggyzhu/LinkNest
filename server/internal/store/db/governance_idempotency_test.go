package db

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type idempotencyExecDB struct {
	query string
	args  []any
	err   error
}

func (d *idempotencyExecDB) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	d.query = query
	d.args = append([]any(nil), args...)
	return pgconn.NewCommandTag("DELETE 0"), d.err
}

func (*idempotencyExecDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query")
}

func (*idempotencyExecDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func TestDeleteOldIdempotencyKeysKeepsActiveRequests(t *testing.T) {
	fake := &idempotencyExecDB{}
	if err := New(fake).DeleteOldIdempotencyKeys(context.Background(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.query, "status_code <> 0") {
		t.Fatal("cleanup can remove a still-active reservation")
	}
}
