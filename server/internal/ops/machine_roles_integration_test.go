package ops

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/ipiggyzhu/linknest/server/internal/apierr"
	"github.com/ipiggyzhu/linknest/server/internal/store"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
	"github.com/ipiggyzhu/linknest/server/internal/testutil"
)

func TestMachineSetRolesPlanApplyAndClear(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	if _, err := st.EnsureMachine(ctx, "role-test-home"); err != nil {
		t.Fatal(err)
	}
	op := &MachineSetRoles{}
	raw := json.RawMessage(`{"machine":"role-test-home","roles":["landing","front"]}`)
	draft, err := op.Plan(ctx, st.Queries, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Tx(ctx, func(q *db.Queries, _ pgx.Tx) error {
		_, err := op.Apply(ctx, q, mustJSON(draft.Resolved))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetMachineRoles(ctx, "role-test-home")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Roles, []string{"front", "landing"}) {
		t.Fatalf("roles after apply = %#v", got.Roles)
	}

	clearRaw := json.RawMessage(`{"machine":"role-test-home","roles":[]}`)
	clearDraft, err := op.Plan(ctx, st.Queries, clearRaw)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Tx(ctx, func(q *db.Queries, _ pgx.Tx) error {
		_, err := op.Apply(ctx, q, mustJSON(clearDraft.Resolved))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	_, err = st.GetMachineRoles(ctx, "role-test-home")
	if !store.IsNotFound(err) {
		t.Fatalf("role row after clear = %v, want no row", err)
	}

	_, err = op.Plan(ctx, st.Queries, json.RawMessage(`{"machine":"role-test-home","roles":["middle"]}`))
	if apierr.From(err).Code != "invalid_machine_role" {
		t.Fatalf("invalid role error = %v", err)
	}
}

func TestMachineSetRolesCanCleanUpAnOrphanedRole(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	if _, err := st.SetMachineRoles(ctx, db.SetMachineRolesParams{Host: "orphaned-host", Roles: []string{"front"}}); err != nil {
		t.Fatal(err)
	}
	op := &MachineSetRoles{}
	draft, err := op.Plan(ctx, st.Queries, json.RawMessage(`{"machine":"orphaned-host","roles":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Tx(ctx, func(q *db.Queries, _ pgx.Tx) error {
		_, err := op.Apply(ctx, q, mustJSON(draft.Resolved))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetMachineRoles(ctx, "orphaned-host"); !store.IsNotFound(err) {
		t.Fatalf("orphaned role row was not removed: %v", err)
	}
}
