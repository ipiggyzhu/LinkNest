package change

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/ipiggyzhu/linknest/server/internal/apierr"
	"github.com/ipiggyzhu/linknest/server/internal/secret"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
	"github.com/ipiggyzhu/linknest/server/internal/testutil"
)

func TestApplyRejectsPlansThatCannotBeApplied(t *testing.T) {
	ctx := context.Background()
	st := testutil.Store(t)
	engine := NewEngine(st, Thresholds{}, time.Hour, time.Hour, testutil.Logger())

	tests := []struct {
		name      string
		status    string
		expiresAt time.Time
		wantState string
	}{
		{name: "not planned", status: "applied", expiresAt: time.Now().Add(time.Hour), wantState: "applied"},
		{name: "planned but expired", status: "planned", expiresAt: time.Now().Add(-time.Hour), wantState: "expired"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := secret.ID("chg")
			if err := st.InsertChangePlan(ctx, db.InsertChangePlanParams{
				ID:           id,
				Kind:         "test.operation",
				Params:       json.RawMessage(`{}`),
				Steps:        json.RawMessage(`[]`),
				Diff:         json.RawMessage(`[]`),
				Impact:       json.RawMessage(`{}`),
				Targets:      json.RawMessage(`[]`),
				Summary:      "test plan",
				DeclaredRisk: string(Normal),
				Risk:         string(Normal),
				SubjectKind:  "operator",
				Entry:        "test",
				ExpiresAt:    tt.expiresAt,
			}); err != nil {
				t.Fatal(err)
			}
			if tt.status != "planned" {
				if err := st.SetChangePlanStatus(ctx, db.SetChangePlanStatusParams{ID: id, Status: tt.status}); err != nil {
					t.Fatal(err)
				}
			}

			plan, err := engine.Apply(ctx, Actor{CanWrite: true}, id)
			if plan != nil {
				t.Fatalf("Apply() plan = %#v, want nil", plan)
			}
			apiError := apierr.From(err)
			if apiError.Status != 409 || apiError.Code != "change_not_planned" {
				t.Fatalf("Apply() error = %#v, want HTTP 409 change_not_planned", apiError)
			}

			row, err := st.GetChangePlan(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if row.Status != tt.wantState {
				t.Fatalf("persisted status = %q, want %q", row.Status, tt.wantState)
			}
		})
	}
}
