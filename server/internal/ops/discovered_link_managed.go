package ops

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ipiggyzhu/linknest/server/internal/apierr"
	"github.com/ipiggyzhu/linknest/server/internal/change"
	"github.com/ipiggyzhu/linknest/server/internal/relay"
	"github.com/ipiggyzhu/linknest/server/internal/store"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
)

type DiscoveredLinkManaged struct{ d *Deps }

func (*DiscoveredLinkManaged) Kind() string      { return "discovered_link.managed" }
func (*DiscoveredLinkManaged) Risk() change.Risk { return change.Normal }

type discoveredLinkManagedParams struct {
	CandidateID  string `json:"candidate_id"`
	RouteID      int64  `json:"route_id"`
	NodeID       int64  `json:"node_id"`
	EntryAddress string `json:"entry_address"`
	EntryPort    int    `json:"entry_port"`
}

type discoveredLinkManagedResolved struct {
	CandidateID    string       `json:"candidate_id"`
	RouteID        int64        `json:"route_id"`
	NodeID         int64        `json:"node_id"`
	EntryAddress   string       `json:"entry_address"`
	EntryPort      int          `json:"entry_port"`
	ManagedEntry   plannedEntry `json:"managed_entry"`
	ExistingEntry  int64        `json:"existing_entry_id,omitempty"`
	ManualEntryIDs []int64      `json:"manual_entry_ids"`
}

func (o *DiscoveredLinkManaged) Plan(ctx context.Context, q *db.Queries, raw json.RawMessage) (*change.Draft, error) {
	p, err := decode[discoveredLinkManagedParams](raw)
	if err != nil {
		return nil, err
	}
	if p.CandidateID == "" || p.RouteID <= 0 || p.NodeID <= 0 {
		return nil, apierr.BadRequest("invalid_discovered_link", "托管化需要已认领候选、线路和落地节点")
	}
	route, err := q.GetRoute(ctx, p.RouteID)
	if store.IsNotFound(err) {
		return nil, apierr.NotFound("route_not_found", "线路 %d 不存在", p.RouteID)
	}
	if err != nil {
		return nil, err
	}
	node, err := q.GetNode(ctx, p.NodeID)
	if store.IsNotFound(err) {
		return nil, apierr.NotFound("landing_node_not_found", "落地节点 %d 不存在", p.NodeID)
	}
	if err != nil {
		return nil, err
	}
	entries, err := q.ListNodeEntries(ctx, node.ID)
	if err != nil {
		return nil, err
	}
	resolved := discoveredLinkManagedResolved{
		CandidateID: p.CandidateID, RouteID: route.ID, NodeID: node.ID, EntryAddress: p.EntryAddress, EntryPort: p.EntryPort,
	}
	var manualEntries []db.NodeEntry
	for _, entry := range entries {
		if entry.RouteID == nil || *entry.RouteID != route.ID {
			continue
		}
		forwards, err := q.ListEntryForwards(ctx, entry.ID)
		if err != nil {
			return nil, err
		}
		manual := false
		for _, forward := range forwards {
			if forward.Mode == "manual" {
				manual = true
			}
			if forward.Mode != "manual" {
				return nil, apierr.Conflict("discovered_link_already_managed", "线路 %s 已有托管转发", route.Code)
			}
		}
		if manual {
			resolved.ManualEntryIDs = append(resolved.ManualEntryIDs, entry.ID)
			manualEntries = append(manualEntries, entry)
		}
	}
	if len(resolved.ManualEntryIDs) == 0 {
		return nil, apierr.Conflict("manual_route_required", "线路 %s 没有已认领的 manual 转发", route.Code)
	}

	var currentEntry *db.NodeEntry
	for i := range entries {
		if relay.EntryKind(entries[i]) != relay.KindDirect {
			continue
		}
		if currentEntry == nil || (!currentEntry.Enabled && entries[i].Enabled) {
			currentEntry = &entries[i]
		}
	}
	if currentEntry == nil && p.EntryAddress != "" && p.EntryPort > 0 {
		for i := range entries {
			entry := entries[i]
			if entry.Enabled && relay.EntryKind(entry) == relay.KindCustom && entry.Address == p.EntryAddress && int(entry.Port) == p.EntryPort {
				currentEntry = &entries[i]
				break
			}
		}
	}

	machines, err := q.ListMachinesByIDs(ctx, route.Hops)
	if err != nil {
		return nil, err
	}
	if len(machines) != len(route.Hops) || len(route.Hops) == 0 {
		return nil, apierr.Conflict("invalid_route_hops", "线路 %s 的转发机器不完整", route.Code)
	}
	byID := make(map[int64]db.Machine, len(machines))
	for _, machine := range machines {
		byID[machine.ID] = machine
	}
	hops := make([]db.Machine, len(route.Hops))
	for i, id := range route.Hops {
		machine, ok := byID[id]
		if !ok {
			return nil, apierr.NotFound("forward_machine_not_found", "线路机器 %d 不存在", id)
		}
		hops[i] = machine
	}
	managed, err := planRelayEntry(ctx, q, newOccupancy(), node, route, hops)
	if err != nil {
		return nil, err
	}
	managed.Sort = int(node.Sort)
	if currentEntry != nil {
		resolved.ExistingEntry = currentEntry.ID
	}
	resolved.ManagedEntry = managed

	users, err := q.CountUsersOfNodes(ctx, []int64{node.ID})
	if err != nil {
		return nil, err
	}
	targets := []change.Target{routeTarget(route), nodeTarget(node)}
	for _, entry := range manualEntries {
		targets = append(targets, entryTarget(entry))
	}
	if currentEntry != nil {
		targets = append(targets, entryTarget(*currentEntry))
	}
	for _, machine := range machines {
		targets = append(targets, machineTarget(machine))
	}
	first := managed.Forwards[0]
	return &change.Draft{
		Summary: fmt.Sprintf("为已认领线路 %s 创建并切换到托管入口", route.Code),
		Steps: []string{
			fmt.Sprintf("为 %s 分配新端口并创建非 manual 托管转发：%s", node.Name, describeForwards(managed.Forwards)),
			"切换订阅到新托管入口，并停用旧 manual 入口登记但保留其转发记录",
			"不自动停止旧 manual 系统中的转发规则；是否停用由用户决定",
		},
		Diff: []change.DiffEntry{
			{Field: "managed_entry", Before: nil, After: managed},
			{Field: "manual_entry", Before: resolved.ManualEntryIDs, After: "disabled; forwards retained"},
			{Field: "subscription", Before: "manual route entry", After: fmt.Sprintf("%s:%d", relay.Address(hops[0]), first.PublicPort)},
		},
		Impact:   change.Impact{Users: users, Nodes: 1},
		Targets:  targets,
		Resolved: resolved,
	}, nil
}

func (o *DiscoveredLinkManaged) Apply(ctx context.Context, q *db.Queries, raw json.RawMessage) (any, error) {
	p, err := decode[discoveredLinkManagedResolved](raw)
	if err != nil {
		return nil, err
	}
	if result, ok, err := existingManagedResult(ctx, q, p.NodeID, p.RouteID); err != nil {
		return nil, err
	} else if ok {
		result["status"] = "already_managed"
		return result, nil
	}
	for _, entryID := range p.ManualEntryIDs {
		entry, err := q.GetEntry(ctx, entryID)
		if err != nil {
			return nil, err
		}
		if entry.Enabled {
			if err := q.SetEntryEnabled(ctx, db.SetEntryEnabledParams{ID: entryID, Enabled: false}); err != nil {
				return nil, err
			}
		}
	}
	entryID := p.ExistingEntry
	if entryID != 0 {
		entry, err := q.GetEntry(ctx, entryID)
		if err != nil {
			return nil, err
		}
		entryKind := relay.EntryKind(entry)
		if entry.NodeID != p.NodeID || entry.RouteID != nil ||
			(entryKind != relay.KindDirect && (entryKind != relay.KindCustom || entry.Address != p.EntryAddress || int(entry.Port) != p.EntryPort)) {
			return nil, apierr.Conflict("entry_changed", "用于切换的当前订阅入口已变化，请重新预演")
		}
		if err := q.SetEntryRoute(ctx, db.SetEntryRouteParams{ID: entryID, RouteID: &p.RouteID}); err != nil {
			return nil, err
		}
		if entryKind == relay.KindCustom {
			if err := q.SetEntryOverride(ctx, db.SetEntryOverrideParams{ID: entryID, Address: "", Port: 0}); err != nil {
				return nil, err
			}
		}
		if !entry.Enabled {
			if err := q.SetEntryEnabled(ctx, db.SetEntryEnabledParams{ID: entryID, Enabled: true}); err != nil {
				return nil, err
			}
		}
		occ := newOccupancy()
		for _, forward := range p.ManagedEntry.Forwards {
			machine, err := q.GetMachine(ctx, forward.MachineID)
			if err != nil {
				return nil, err
			}
			occupied, err := occ.of(ctx, q, machine)
			if err != nil {
				return nil, err
			}
			if err := relay.Check(relay.Hop{Machine: machine, Occupied: occupied}, forward.ListenPort); err != nil {
				return nil, err
			}
			occupied.Add(forward.ListenPort, "本次计划已分配")
			_, err = q.CreateForward(ctx, db.CreateForwardParams{
				EntryID: entryID, Hop: int32(forward.Hop), MachineID: forward.MachineID, ListenPort: int32(forward.ListenPort),
				PublicPort: int32(forward.PublicPort), TargetHost: forward.TargetHost, TargetPort: int32(forward.TargetPort),
				Mode: forward.Mode, TargetIp: relay.LiteralIP(forward.TargetHost),
			})
			if isUniqueViolation(err) {
				return nil, apierr.Conflict("port_taken", "机器 %s 的端口 %d 在预演后被占用", forward.Machine, forward.ListenPort).WithHint("重新预演一次")
			}
			if err != nil {
				return nil, err
			}
		}
		if err := q.BumpNodeVersion(ctx, p.NodeID); err != nil {
			return nil, err
		}
	} else {
		entry, err := applyPlannedEntry(ctx, q, p.ManagedEntry)
		if err != nil {
			return nil, err
		}
		entryID = entry.ID
	}
	return discoveredManagedResult(ctx, q, p.NodeID, p.RouteID, entryID, "managed")
}

func existingManagedResult(ctx context.Context, q *db.Queries, nodeID, routeID int64) (map[string]any, bool, error) {
	entries, err := q.ListNodeEntries(ctx, nodeID)
	if err != nil {
		return nil, false, err
	}
	for _, entry := range entries {
		if entry.RouteID == nil || *entry.RouteID != routeID {
			continue
		}
		forwards, err := q.ListEntryForwards(ctx, entry.ID)
		if err != nil {
			return nil, false, err
		}
		for _, forward := range forwards {
			if forward.Mode != "manual" {
				result, err := discoveredManagedResult(ctx, q, nodeID, routeID, entry.ID, "already_managed")
				return result, true, err
			}
		}
	}
	return nil, false, nil
}

func discoveredManagedResult(ctx context.Context, q *db.Queries, nodeID, routeID, managedEntryID int64, status string) (map[string]any, error) {
	entries, err := q.ListNodeEntries(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	manualEntryIDs := make([]int64, 0)
	for _, entry := range entries {
		if entry.RouteID == nil || *entry.RouteID != routeID {
			continue
		}
		forwards, err := q.ListEntryForwards(ctx, entry.ID)
		if err != nil {
			return nil, err
		}
		manual := false
		for _, forward := range forwards {
			manual = manual || forward.Mode == "manual"
		}
		if manual {
			manualEntryIDs = append(manualEntryIDs, entry.ID)
		}
	}
	managed, err := q.GetEntry(ctx, managedEntryID)
	if err != nil {
		return nil, err
	}
	forwards, err := q.ListEntryForwards(ctx, managedEntryID)
	if err != nil {
		return nil, err
	}
	var first db.Forward
	if len(forwards) > 0 {
		first = forwards[0]
	}
	manualEntryURLs := make([]string, 0, len(manualEntryIDs))
	for _, manualEntryID := range manualEntryIDs {
		manualEntryURLs = append(manualEntryURLs, fmt.Sprintf("POST /api/v1/nodes/%d/entries/%d:enable", nodeID, manualEntryID))
	}
	return map[string]any{
		"status": status, "route_id": routeID, "managed_entry_id": managedEntryID, "manual_entry_ids": manualEntryIDs,
		"listen_port": first.ListenPort, "public_port": first.PublicPort,
		"rollback": map[string]any{
			"disable_managed_entry":        fmt.Sprintf("POST /api/v1/nodes/%d/entries/%d:disable", nodeID, managed.ID),
			"enable_manual_entries":        manualEntryIDs,
			"enable_manual_entry_urls":     manualEntryURLs,
			"manual_entry_enable_template": fmt.Sprintf("POST /api/v1/nodes/%d/entries/{entry_id}:enable", nodeID),
			"old_manual_forwarding":        "未自动停止或删除；是否停用旧系统中的转发规则由用户决定",
		},
	}, nil
}
