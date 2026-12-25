package billing_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/ipiggyzhu/linknest/server/internal/billing"
	"github.com/ipiggyzhu/linknest/server/internal/events"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
	"github.com/ipiggyzhu/linknest/server/internal/testutil"
)

// 多个实例同时处理上报时，每条上报只入账一次；节点倍率按上报时的值计算。
func TestConcurrentProcessingCountsOnce(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	ev := events.NewRecorder(st, testutil.Logger())
	plan, err := st.CreatePlan(ctx, db.CreatePlanParams{Code: "p", Name: "p", TransferBytes: 1 << 40, ResetMethod: "never", Prices: []byte("{}")})
	if err != nil {
		t.Fatal(err)
	}
	var users []db.User
	for i := 0; i < 5; i++ {
		u, err := st.CreateUser(ctx, db.CreateUserParams{Email: fmt.Sprintf("c%d@example.com", i), PasswordAlgo: "argon2id",
			Uuid: fmt.Sprintf("uuid-%d", i), SubToken: fmt.Sprintf("tok-%d", i), PlanID: &plan.ID, TransferBytes: 1 << 40})
		if err != nil {
			t.Fatal(err)
		}
		users = append(users, u)
	}
	const reports = 300
	for i := 0; i < reports; i++ {
		payload := map[string][2]float64{}
		for _, u := range users {
			payload[fmt.Sprint(u.ID)] = [2]float64{100, 200}
		}
		b, _ := json.Marshal(payload)
		if err := st.InsertTrafficReport(ctx, db.InsertTrafficReportParams{NodeID: 1, Rate: 1.5, Payload: b}); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := billing.NewProcessor(st, ev, time.UTC, testutil.Logger())
			if _, err := p.ProcessReports(ctx); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	for _, u := range users {
		got, _ := st.GetUser(ctx, u.ID)
		if got.UsedUp != reports*150 || got.UsedDown != reports*300 {
			t.Fatalf("user %d: up=%d down=%d", u.ID, got.UsedUp, got.UsedDown)
		}
	}
	total, _ := st.TotalTrafficOnDay(ctx, time.Date(time.Now().UTC().Year(), time.Now().UTC().Month(), time.Now().UTC().Day(), 0, 0, 0, 0, time.UTC))
	if total != reports*450*int64(len(users)) {
		t.Fatalf("node daily total: %d", total)
	}
}

func TestResetDue(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	ev := events.NewRecorder(st, testutil.Logger())
	plan, _ := st.CreatePlan(ctx, db.CreatePlanParams{Code: "p", Name: "p", TransferBytes: 100, ResetMethod: "calendar_month", Prices: []byte("{}")})
	past := time.Now().Add(-time.Minute)
	u, err := st.CreateUser(ctx, db.CreateUserParams{Email: "r@example.com", PasswordAlgo: "argon2id", Uuid: "u", SubToken: "t",
		PlanID: &plan.ID, TransferBytes: 100, NextResetAt: &past})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUserTraffic(ctx, db.AddUserTrafficParams{ID: u.ID, Up: 60, Down: 60}); err != nil {
		t.Fatal(err)
	}
	p := billing.NewProcessor(st, ev, time.UTC, testutil.Logger())
	if n, err := p.ResetDue(ctx); err != nil || n != 1 {
		t.Fatalf("reset: %d %v", n, err)
	}
	got, _ := st.GetUser(ctx, u.ID)
	if got.UsedUp+got.UsedDown != 0 || got.NextResetAt == nil || !got.NextResetAt.After(time.Now()) || got.NextResetAt.UTC().Day() != 1 {
		t.Fatalf("after reset: %+v", got)
	}
}

func TestProcessReportsEmptyAndMultipleBatches(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	ev := events.NewRecorder(st, testutil.Logger())
	plan, err := st.CreatePlan(ctx, db.CreatePlanParams{Code: "batch-p", Name: "batch-p", TransferBytes: 1 << 40, ResetMethod: "never", Prices: []byte("{}")})
	if err != nil {
		t.Fatal(err)
	}
	u, err := st.CreateUser(ctx, db.CreateUserParams{Email: "batch@example.com", PasswordAlgo: "argon2id", Uuid: "batch-u", SubToken: "batch-t",
		PlanID: &plan.ID, TransferBytes: 1 << 40})
	if err != nil {
		t.Fatal(err)
	}
	p := billing.NewProcessor(st, ev, time.UTC, testutil.Logger())
	if n, err := p.ProcessReports(ctx); err != nil || n != 0 {
		t.Fatalf("empty ProcessReports = (%d, %v), want (0, nil)", n, err)
	}
	const reports = 501
	for i := 0; i < reports; i++ {
		payload, _ := json.Marshal(map[string][2]float64{fmt.Sprint(u.ID): {1, 2}})
		if err := st.InsertTrafficReport(ctx, db.InsertTrafficReportParams{NodeID: 1, Rate: 1, Payload: payload}); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := p.ProcessReports(ctx); err != nil || n != reports {
		t.Fatalf("multi-batch ProcessReports = (%d, %v), want (%d, nil)", n, err, reports)
	}
	if n, err := p.ProcessReports(ctx); err != nil || n != 0 {
		t.Fatalf("ProcessReports after drain = (%d, %v), want (0, nil)", n, err)
	}
	got, err := st.GetUser(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.UsedUp != reports || got.UsedDown != reports*2 {
		t.Fatalf("usage after multiple batches = (%d, %d), want (%d, %d)", got.UsedUp, got.UsedDown, reports, reports*2)
	}
}

func TestProcessReportsSaturatesMaxInt64Usage(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	ev := events.NewRecorder(st, testutil.Logger())
	plan, err := st.CreatePlan(ctx, db.CreatePlanParams{Code: "max-p", Name: "max-p", TransferBytes: math.MaxInt64, ResetMethod: "never", Prices: []byte("{}")})
	if err != nil {
		t.Fatal(err)
	}
	u, err := st.CreateUser(ctx, db.CreateUserParams{Email: "max@example.com", PasswordAlgo: "argon2id", Uuid: "max-u", SubToken: "max-t",
		PlanID: &plan.ID, TransferBytes: math.MaxInt64})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Pool.Exec(ctx, "UPDATE users SET used_up = $2 WHERE id = $1", u.ID, int64(math.MaxInt64-10)); err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string][2]float64{fmt.Sprint(u.ID): {float64(math.MaxInt64), float64(math.MaxInt64)}})
	if err := st.InsertTrafficReport(ctx, db.InsertTrafficReportParams{NodeID: 1, Rate: 1, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	p := billing.NewProcessor(st, ev, time.UTC, testutil.Logger())
	if n, err := p.ProcessReports(ctx); err != nil || n != 1 {
		t.Fatalf("ProcessReports at MaxInt64 = (%d, %v), want (1, nil)", n, err)
	}
	got, err := st.GetUser(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.UsedUp != math.MaxInt64 || got.UsedDown != math.MaxInt64 || got.OverQuotaAt == nil {
		t.Fatalf("usage after saturation = (%d, %d, over quota %t), want (MaxInt64, MaxInt64, true)", got.UsedUp, got.UsedDown, got.OverQuotaAt != nil)
	}
	day := time.Now().UTC().Truncate(24 * time.Hour)
	var userUp, userDown, nodeUp, nodeDown int64
	if err := st.Pool.QueryRow(ctx, "SELECT up, down FROM user_traffic_daily WHERE user_id = $1 AND day = $2", u.ID, day).Scan(&userUp, &userDown); err != nil {
		t.Fatal(err)
	}
	if err := st.Pool.QueryRow(ctx, "SELECT up, down FROM node_traffic_daily WHERE node_id = 1 AND day = $1", day).Scan(&nodeUp, &nodeDown); err != nil {
		t.Fatal(err)
	}
	if userUp != math.MaxInt64 || userDown != math.MaxInt64 || nodeUp != math.MaxInt64 || nodeDown != math.MaxInt64 {
		t.Fatalf("daily totals did not saturate: user=(%d,%d) node=(%d,%d)", userUp, userDown, nodeUp, nodeDown)
	}
	if total, err := st.TotalTrafficOnDay(ctx, day); err != nil || total != math.MaxInt64 {
		t.Fatalf("TotalTrafficOnDay = (%d, %v), want (MaxInt64, nil)", total, err)
	}
	if n, err := p.ProcessReports(ctx); err != nil || n != 0 {
		t.Fatalf("ProcessReports after saturated report = (%d, %v), want (0, nil)", n, err)
	}
}

func TestConcurrentResetDueResetsLockedUserOnlyOnce(t *testing.T) {
	st := testutil.Store(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ev := events.NewRecorder(st, testutil.Logger())
	plan, err := st.CreatePlan(ctx, db.CreatePlanParams{Code: "reset-race-p", Name: "reset-race-p", TransferBytes: 100,
		ResetMethod: "calendar_month", Prices: []byte("{}")})
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Minute)
	u, err := st.CreateUser(ctx, db.CreateUserParams{Email: "reset-race@example.com", PasswordAlgo: "argon2id", Uuid: "reset-race-u", SubToken: "reset-race-t",
		PlanID: &plan.ID, TransferBytes: 100, NextResetAt: &past})
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		count int
		err   error
	}
	const workers = 4
	start := make(chan struct{})
	done := make(chan result, workers)
	for i := 0; i < workers; i++ {
		go func() {
			<-start
			p := billing.NewProcessor(st, ev, time.UTC, testutil.Logger())
			n, err := p.ResetDue(ctx)
			done <- result{count: n, err: err}
		}()
	}
	close(start)

	resetCount := 0
	for i := 0; i < workers; i++ {
		select {
		case r := <-done:
			if r.err != nil {
				t.Fatal(r.err)
			}
			resetCount += r.count
		case <-ctx.Done():
			t.Fatal("timed out waiting for concurrent reset")
		}
	}
	if resetCount != 1 {
		t.Fatalf("concurrent ResetDue reset count = %d, want exactly 1", resetCount)
	}
	p := billing.NewProcessor(st, ev, time.UTC, testutil.Logger())
	if n, err := p.ResetDue(ctx); err != nil || n != 0 {
		t.Fatalf("ResetDue after concurrent reset = (%d, %v), want (0, nil)", n, err)
	}
	got, err := st.GetUser(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.NextResetAt == nil || !got.NextResetAt.After(time.Now()) {
		t.Fatalf("next reset was not advanced: %v", got.NextResetAt)
	}
}

func TestCleanupReturnsAuthFailuresError(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	if _, err := st.Pool.Exec(ctx, "DROP TABLE auth_failures"); err != nil {
		t.Fatal(err)
	}
	p := billing.NewProcessor(st, events.NewRecorder(st, testutil.Logger()), time.UTC, testutil.Logger())
	if err := p.Cleanup(ctx, time.Minute); err == nil {
		t.Fatal("Cleanup succeeded after auth_failures was removed")
	}
}

func TestCleanupReturnsPasswordResetsError(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	if _, err := st.Pool.Exec(ctx, "DROP TABLE password_resets"); err != nil {
		t.Fatal(err)
	}
	p := billing.NewProcessor(st, events.NewRecorder(st, testutil.Logger()), time.UTC, testutil.Logger())
	if err := p.Cleanup(ctx, time.Minute); err == nil {
		t.Fatal("Cleanup succeeded after password_resets was removed")
	}
}

func TestCleanupReturnsCLIGrantsError(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	if _, err := st.Pool.Exec(ctx, "DROP TABLE cli_grants"); err != nil {
		t.Fatal(err)
	}
	p := billing.NewProcessor(st, events.NewRecorder(st, testutil.Logger()), time.UTC, testutil.Logger())
	if err := p.Cleanup(ctx, time.Minute); err == nil {
		t.Fatal("Cleanup succeeded after cli_grants was removed")
	}
}
