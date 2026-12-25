package ops

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/ipiggyzhu/linknest/server/internal/apierr"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
	"github.com/ipiggyzhu/linknest/server/internal/testutil"
)

func TestMachineLinkCreatesOneEntryPerLandingNode(t *testing.T) {
	st := testutil.Store(t)
	ctx := context.Background()
	front, err := st.EnsureMachine(ctx, "link-front")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Pool.Exec(ctx, "UPDATE machines SET token_hash = $2 WHERE id = $1", front.ID, []byte("front-token")); err != nil {
		t.Fatal(err)
	}
	for host, roles := range map[string][]string{"link-front": {"front"}, "link-home": {"landing"}} {
		if _, err := st.SetMachineRoles(ctx, db.SetMachineRolesParams{Host: host, Roles: roles}); err != nil {
			t.Fatal(err)
		}
	}
	for _, node := range []struct {
		code string
		host string
		port int
	}{{"home-node-a", "link-home", 8443}, {"home-node-b", "link-home", 9443}, {"other-node", "other-home", 10443}} {
		_, err := st.Pool.Exec(ctx, `INSERT INTO nodes (code, name, host, address, protocol, port, server_port)
			VALUES ($1, $2, $3, '203.0.113.10', 'shadowsocks', $4, $4)`, node.code, node.code, node.host, node.port)
		if err != nil {
			t.Fatal(err)
		}
	}
	// A node can already have an entry on another one-hop route through this front.
	// That must not count as an entry on the machine-link route being planned.
	otherRoute, err := st.CreateRoute(ctx, db.CreateRouteParams{
		Code: "existing-front-route", Name: "已有前置线路", Hops: []int64{front.ID}, EntryPeers: []int64{},
	})
	if err != nil {
		t.Fatal(err)
	}
	nodeA, err := st.GetNodeByCode(ctx, "home-node-a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateEntry(ctx, db.CreateEntryParams{
		NodeID: nodeA.ID, RouteID: &otherRoute.ID, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}

	op := &MachineLink{}
	raw := json.RawMessage(`{"front_machine":"link-front","landing_machine":"link-home"}`)
	draft, err := op.Plan(ctx, st.Queries, raw)
	if err != nil {
		t.Fatal(err)
	}
	resolved, ok := draft.Resolved.(machineLinkResolved)
	if !ok {
		t.Fatalf("resolved type = %T", draft.Resolved)
	}
	if len(resolved.Entries) != 2 {
		t.Fatalf("planned entries = %d, want one for each landing node", len(resolved.Entries))
	}
	if err := st.Tx(ctx, func(q *db.Queries, _ pgx.Tx) error {
		_, err := op.Apply(ctx, q, mustJSON(draft.Resolved))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	routes, err := st.ListRoutes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 2 {
		t.Fatalf("routes after link = %d, want existing route plus machine-link route", len(routes))
	}
	linkedRoute, err := st.GetRouteByCode(ctx, machineLinkCode("link-front", "link-home"))
	if err != nil {
		t.Fatal(err)
	}
	if len(linkedRoute.Hops) != 1 || linkedRoute.Hops[0] != front.ID {
		t.Fatalf("machine-link route = %#v", linkedRoute)
	}
	entries, err := st.ListRouteEntries(ctx, &linkedRoute.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("created entries = %d, want 2", len(entries))
	}
	_, err = op.Plan(ctx, st.Queries, raw)
	if apierr.From(err).Code != "machine_link_exists" {
		t.Fatalf("repeating a completed link = %v, want machine_link_exists", err)
	}
	wrongLanding := json.RawMessage(`{"front_machine":"link-front","landing_machine":"link-home","nodes":["other-node"]}`)
	_, err = op.Plan(ctx, st.Queries, wrongLanding)
	if apierr.From(err).Code != "node_not_on_landing_machine" {
		t.Fatalf("selecting a node on another host = %v, want node_not_on_landing_machine", err)
	}
}
