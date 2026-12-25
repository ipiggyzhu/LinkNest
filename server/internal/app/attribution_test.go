package app

import (
	"context"
	"fmt"
	"testing"
)

func TestUniProxyRejectsUsersNotAssignedToNode(t *testing.T) {
	h := newHarness(t, nil)
	ctx := context.Background()
	_, _, _, _ = setup(h)
	expect(t, h.api("POST", "/api/v1/plans", map[string]any{"code": "basic", "name": "基础", "transfer_gb": 100}), 200)
	expect(t, h.api("POST", "/api/v1/users", map[string]any{"email": "outsider@example.com", "plan": "basic", "password": "password-123", "days": 30}), 200)
	outsider, err := h.a.Store.GetUserByEmail(ctx, "outsider@example.com")
	if err != nil {
		t.Fatal(err)
	}
	assigned, err := h.a.Store.GetUserByEmail(ctx, "u1@example.com")
	if err != nil {
		t.Fatal(err)
	}

	expect(t, h.api("POST", "/api/v1/nodes:provision", map[string]any{
		"template": "jp-premium", "address": "203.0.113.44", "host": "xboard-01", "plans": []string{"premium"}, "backend": "uniproxy",
	}), 200)
	n, err := h.a.Store.GetNodeByCode(ctx, "xboard-01")
	if err != nil {
		t.Fatal(err)
	}
	r := h.api("GET", "/api/v1/nodes/xboard-01/install-cmd", nil)
	expect(t, r, 200)
	nodes, _ := dig(r.body, "config.Nodes").([]any)
	if len(nodes) != 1 {
		t.Fatalf("install command nodes: %s", r.raw)
	}
	key, _ := nodes[0].(map[string]any)["ApiKey"].(string)
	if key == "" {
		t.Fatalf("missing node key: %s", r.raw)
	}

	query := fmt.Sprintf("?node_type=vless&node_id=%d&token=%s", n.ID, key)
	expect(t, h.do("POST", "/api/v1/server/UniProxy/push"+query, map[string]any{
		fmt.Sprint(assigned.ID): []int64{100, 200}, fmt.Sprint(outsider.ID): []int64{900, 1200},
	}, nil), 200)
	if count, err := h.a.Billing.ProcessReports(ctx); err != nil || count != 1 {
		t.Fatalf("process reports: %d %v", count, err)
	}
	assigned, err = h.a.Store.GetUser(ctx, assigned.ID)
	if err != nil || assigned.UsedUp != 100 || assigned.UsedDown != 200 {
		t.Fatalf("assigned user usage: up=%d down=%d err=%v", assigned.UsedUp, assigned.UsedDown, err)
	}
	outsider, err = h.a.Store.GetUser(ctx, outsider.ID)
	if err != nil || outsider.UsedUp != 0 || outsider.UsedDown != 0 {
		t.Fatalf("unassigned user usage: up=%d down=%d err=%v", outsider.UsedUp, outsider.UsedDown, err)
	}

	expect(t, h.do("POST", "/api/v1/server/UniProxy/alive"+query, map[string]any{
		fmt.Sprint(assigned.ID): []string{"198.51.100.1:5000"}, fmt.Sprint(outsider.ID): []string{"198.51.100.2:5000"},
	}, nil), 200)
	var aliveCount int
	if err := h.a.Store.Pool.QueryRow(ctx, "SELECT count(*) FROM node_alive WHERE node_id = $1 AND user_id = $2", n.ID, outsider.ID).Scan(&aliveCount); err != nil {
		t.Fatal(err)
	}
	if aliveCount != 0 {
		t.Fatalf("unassigned user's alive state stored %d times", aliveCount)
	}
}
