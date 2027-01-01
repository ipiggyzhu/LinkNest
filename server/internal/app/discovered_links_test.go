package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ipiggyzhu/linknest/nodeapi"
)

func TestDiscoveredLinkAdoptIsManualIdempotentAndSubscriptionStable(t *testing.T) {
	env := newRelayEnv(t)
	h := env.h
	ctx := context.Background()
	if _, err := h.a.Store.Pool.Exec(ctx, `UPDATE machines SET public_address = '198.51.100.1' WHERE id = $1`, env.gz.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.a.Store.Pool.Exec(ctx, `UPDATE nodes SET address = '203.0.113.9', port = 443, server_port = 443 WHERE id = $1`, env.node.ID); err != nil {
		t.Fatal(err)
	}
	before := env.sub(env.subTokens[0], "clash-verge/v1.7")
	raw := `### addr
198.51.100.1/24
### iptables
-A PREROUTING -p tcp -m tcp --dport 41000 -j DNAT --to-destination 203.0.113.9:443
-A PREROUTING -p tcp -m tcp --dport 41001 -j DNAT --to-destination 198.51.100.99:443
`
	expect(t, env.machineDo(env.gzTok, nodeapi.PathReport, nodeapi.ReportRequest{Spool: "discovery", Seq: 1, At: time.Now(),
		Discovery: &nodeapi.DiscoveryReport{At: time.Now(), Raw: raw}}), 200)
	list := h.api("GET", "/api/v1/discovered-links", nil)
	expect(t, list, 200)
	var response struct {
		Items []struct {
			ID             string `json:"id"`
			ListenPort     int    `json:"listen_port"`
			Status         string `json:"status"`
			ExternalTarget bool   `json:"external_target"`
			LandingNodeID  int64  `json:"landing_node_id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(list.raw, &response); err != nil {
		t.Fatal(err)
	}
	var candidateID, externalID string
	for _, item := range response.Items {
		if item.ListenPort == 41000 && item.Status == "candidate" && item.LandingNodeID == env.node.ID {
			candidateID = item.ID
		}
		if item.ListenPort == 41001 && item.ExternalTarget {
			externalID = item.ID
		}
	}
	if candidateID == "" || externalID == "" {
		t.Fatalf("candidate mapping: %+v", response.Items)
	}
	preview := h.api("POST", "/api/v1/discovered-links/"+candidateID+":adopt", map[string]any{"dry_run": true})
	expect(t, preview, 200)
	if preview.str("status") != "planned" || !strings.Contains(preview.raw2(), "subscription") {
		t.Fatalf("adopt preview: %s", preview.raw)
	}
	adopted := h.api("POST", "/api/v1/discovered-links/"+candidateID+":adopt", map[string]any{})
	expect(t, adopted, 200)
	if adopted.str("status") != "applied" {
		t.Fatalf("adopt result: %s", adopted.raw)
	}
	after := env.sub(env.subTokens[0], "clash-verge/v1.7")
	if before != after {
		t.Fatalf("adoption changed subscription\nbefore: %s\nafter: %s", before, after)
	}
	forwards, err := h.a.Store.ListForwards(ctx)
	if err != nil || len(forwards) != 1 || forwards[0].Mode != "manual" || forwards[0].ListenPort != 41000 {
		t.Fatalf("manual forwards: %+v %v", forwards, err)
	}
	repeated := h.api("POST", "/api/v1/discovered-links/"+candidateID+":adopt", map[string]any{})
	expect(t, repeated, 200)
	if repeated.str("status") != "already_adopted" {
		t.Fatalf("repeat adopt: %s", repeated.raw)
	}
	adoptedList := h.api("GET", "/api/v1/discovered-links", nil)
	expect(t, adoptedList, 200)
	var adoptedResponse struct {
		Items []struct {
			ID        string   `json:"id"`
			Status    string   `json:"status"`
			Conflicts []string `json:"conflicts"`
		} `json:"items"`
	}
	if err := json.Unmarshal(adoptedList.raw, &adoptedResponse); err != nil {
		t.Fatal(err)
	}
	foundAdopted := false
	for _, item := range adoptedResponse.Items {
		if item.ID == candidateID {
			foundAdopted = true
			if item.Status != "adopted" || len(item.Conflicts) != 0 {
				t.Fatalf("adopted candidate should not report its own manual forward as a conflict: %+v", item)
			}
		}
	}
	if !foundAdopted {
		t.Fatalf("adopted candidate missing from response: %s", adoptedList.raw)
	}
	external := h.api("POST", "/api/v1/discovered-links/"+externalID+":adopt", map[string]any{})
	expect(t, external, 409)
	if external.str("error.code") != "external_target" {
		t.Fatalf("external target response: %s", external.raw)
	}
}

func TestDiscoveredLinkManagedCreatesParallelPortAndIsIdempotent(t *testing.T) {
	env := newRelayEnv(t)
	h := env.h
	ctx := context.Background()
	if _, err := h.a.Store.Pool.Exec(ctx, `UPDATE machines SET public_address = '198.51.100.1' WHERE id = $1`, env.gz.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.a.Store.Pool.Exec(ctx, `UPDATE nodes SET address = '203.0.113.9', port = 443, server_port = 443 WHERE id = $1`, env.node.ID); err != nil {
		t.Fatal(err)
	}
	raw := `### addr
198.51.100.1/24
### iptables
-A PREROUTING -p tcp -m tcp --dport 41000 -j DNAT --to-destination 203.0.113.9:443
`
	expect(t, env.machineDo(env.gzTok, nodeapi.PathReport, nodeapi.ReportRequest{Spool: "discovery", Seq: 1, At: time.Now(),
		Discovery: &nodeapi.DiscoveryReport{At: time.Now(), Raw: raw}}), 200)
	list := h.api("GET", "/api/v1/discovered-links", nil)
	expect(t, list, 200)
	var response struct {
		Items []struct {
			ID         string `json:"id"`
			ListenPort int    `json:"listen_port"`
			Status     string `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(list.raw, &response); err != nil {
		t.Fatal(err)
	}
	var candidateID string
	for _, item := range response.Items {
		if item.ListenPort == 41000 && item.Status == "candidate" {
			candidateID = item.ID
		}
	}
	if candidateID == "" {
		t.Fatalf("manual candidate not found: %+v", response.Items)
	}
	expect(t, h.api("POST", "/api/v1/discovered-links/"+candidateID+":adopt", map[string]any{}), 200)
	before := env.sub(env.subTokens[0], "clash-verge/v1.7")

	network := h.api("PATCH", "/api/v1/machines/gz-01/network", map[string]any{
		"public_address": "198.51.100.1",
		"port_ranges":    []map[string]any{{"local": "41000-41002"}},
		"reserved_ports": []map[string]any{{"local": "41001"}},
	})
	expect(t, network, 200)
	preview := h.api("POST", "/api/v1/discovered-links/"+candidateID+":managed", map[string]any{"dry_run": true})
	expect(t, preview, 200)
	if preview.str("status") != "planned" || !strings.Contains(preview.raw2(), "41002") {
		t.Fatalf("managed preview did not choose the free, non-reserved port: %s", preview.raw)
	}
	if got := env.sub(env.subTokens[0], "clash-verge/v1.7"); got != before {
		t.Fatalf("managed preview changed subscription\nbefore: %s\nafter: %s", before, got)
	}

	managed := h.api("POST", "/api/v1/discovered-links/"+candidateID+":managed", map[string]any{})
	expect(t, managed, 200)
	if managed.str("status") != "applied" {
		t.Fatalf("managed result: %s", managed.raw)
	}
	var result struct {
		Result struct {
			ManagedEntryID int64 `json:"managed_entry_id"`
			ListenPort     int32 `json:"listen_port"`
			Rollback       struct {
				OldManualForwarding string `json:"old_manual_forwarding"`
			} `json:"rollback"`
		} `json:"result"`
	}
	if err := json.Unmarshal(managed.raw, &result); err != nil {
		t.Fatal(err)
	}
	if result.Result.ManagedEntryID == 0 || result.Result.ListenPort == 41000 || result.Result.ListenPort != 41002 {
		t.Fatalf("managed entry did not use a distinct unreserved port: %s", managed.raw)
	}
	if result.Result.Rollback.OldManualForwarding == "" {
		t.Fatalf("managed result omitted rollback instructions: %s", managed.raw)
	}
	forwards, err := h.a.Store.ListForwards(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var manualFound, managedFound bool
	for _, forward := range forwards {
		if forward.Mode == "manual" && forward.ListenPort == 41000 {
			manualFound = true
		}
		if forward.Mode != "manual" && forward.EntryID == result.Result.ManagedEntryID && forward.ListenPort == result.Result.ListenPort {
			managedFound = true
		}
	}
	if !manualFound || !managedFound {
		t.Fatalf("manual registration was not retained alongside managed forward: %+v", forwards)
	}
	after := env.sub(env.subTokens[0], "clash-verge/v1.7")
	if !strings.Contains(after, "41002") || after == before {
		t.Fatalf("subscription did not switch to the managed entry\nbefore: %s\nafter: %s", before, after)
	}
	repeated := h.api("POST", "/api/v1/discovered-links/"+candidateID+":managed", map[string]any{})
	expect(t, repeated, 200)
	if repeated.str("status") != "already_managed" || repeated.str("managed_entry_id") != fmt.Sprint(result.Result.ManagedEntryID) {
		t.Fatalf("repeat managed call duplicated entry: %s", repeated.raw)
	}
	forwards, err = h.a.Store.ListForwards(ctx)
	if err != nil {
		t.Fatal(err)
	}
	managedCount := 0
	for _, forward := range forwards {
		if forward.Mode != "manual" {
			managedCount++
		}
	}
	if managedCount != 1 {
		t.Fatalf("repeat managed call created %d managed forwards: %+v", managedCount, forwards)
	}
}

func TestDiscoveredLinkManagedUsesDefaultRangeWithoutMachineConfig(t *testing.T) {
	env := newRelayEnv(t)
	candidateID := adoptDiscoveredManualCandidate(t, env)

	managed := env.h.api("POST", "/api/v1/discovered-links/"+candidateID+":managed", map[string]any{})
	expect(t, managed, 200)
	var result struct {
		Result struct {
			ListenPort int32 `json:"listen_port"`
		} `json:"result"`
	}
	if err := json.Unmarshal(managed.raw, &result); err != nil {
		t.Fatal(err)
	}
	if port := int(result.Result.ListenPort); port < 40000 || port > 49999 || port == 41000 {
		t.Fatalf("managed port should use the default range and avoid the manual port: %s", managed.raw)
	}
}

func TestDiscoveredLinkManagedRequiresNATPortRange(t *testing.T) {
	env := newRelayEnv(t)
	candidateID := adoptDiscoveredManualCandidate(t, env)
	ctx := context.Background()
	if _, err := env.h.a.Store.Pool.Exec(ctx, `ALTER TABLE machines DROP CONSTRAINT IF EXISTS machines_nat_needs_ranges`); err != nil {
		t.Fatal(err)
	}
	if _, err := env.h.a.Store.Pool.Exec(ctx, `UPDATE machines SET nat = TRUE, port_ranges = '[]' WHERE id = $1`, env.gz.ID); err != nil {
		t.Fatal(err)
	}

	managed := env.h.api("POST", "/api/v1/discovered-links/"+candidateID+":managed", map[string]any{})
	expect(t, managed, 400)
	if managed.str("error.code") != "port_range_required" || !strings.Contains(managed.str("error.hint"), "服务商") {
		t.Fatalf("NAT missing-range response should explain the required provider mapping range: %s", managed.raw)
	}
}

func adoptDiscoveredManualCandidate(t *testing.T, env *relayEnv) string {
	t.Helper()
	ctx := context.Background()
	if _, err := env.h.a.Store.Pool.Exec(ctx, `UPDATE machines SET public_address = '198.51.100.1' WHERE id = $1`, env.gz.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.h.a.Store.Pool.Exec(ctx, `UPDATE nodes SET address = '203.0.113.9', port = 443, server_port = 443 WHERE id = $1`, env.node.ID); err != nil {
		t.Fatal(err)
	}
	raw := `### addr
198.51.100.1/24
### iptables
-A PREROUTING -p tcp -m tcp --dport 41000 -j DNAT --to-destination 203.0.113.9:443
`
	expect(t, env.machineDo(env.gzTok, nodeapi.PathReport, nodeapi.ReportRequest{Spool: "discovery", Seq: 1, At: time.Now(),
		Discovery: &nodeapi.DiscoveryReport{At: time.Now(), Raw: raw}}), 200)
	list := env.h.api("GET", "/api/v1/discovered-links", nil)
	expect(t, list, 200)
	var response struct {
		Items []struct {
			ID         string `json:"id"`
			ListenPort int    `json:"listen_port"`
			Status     string `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(list.raw, &response); err != nil {
		t.Fatal(err)
	}
	for _, item := range response.Items {
		if item.ListenPort == 41000 && item.Status == "candidate" {
			expect(t, env.h.api("POST", "/api/v1/discovered-links/"+item.ID+":adopt", map[string]any{}), 200)
			return item.ID
		}
	}
	t.Fatalf("manual candidate not found: %s", list.raw)
	return ""
}
