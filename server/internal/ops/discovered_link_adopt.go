package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"slices"

	"github.com/ipiggyzhu/linknest/server/internal/apierr"
	"github.com/ipiggyzhu/linknest/server/internal/change"
	"github.com/ipiggyzhu/linknest/server/internal/relay"
	"github.com/ipiggyzhu/linknest/server/internal/store"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
)

type DiscoveredLinkAdopt struct{ d *Deps }

func (*DiscoveredLinkAdopt) Kind() string      { return "discovered_link.adopt" }
func (*DiscoveredLinkAdopt) Risk() change.Risk { return change.Normal }

type discoveredForward struct {
	MachineID  int64  `json:"machine_id"`
	Machine    string `json:"machine"`
	ListenPort int    `json:"listen_port"`
	PublicPort int    `json:"public_port"`
	TargetHost string `json:"target_host"`
	TargetPort int    `json:"target_port"`
}

type discoveredAdoptParams struct {
	CandidateID   string              `json:"candidate_id"`
	RouteCode     string              `json:"route_code"`
	RouteName     string              `json:"route_name"`
	LandingNodeID int64               `json:"landing_node_id"`
	EntryID       int64               `json:"entry_id,omitempty"`
	EntryAddress  string              `json:"entry_address"`
	EntryPort     int                 `json:"entry_port"`
	Forwards      []discoveredForward `json:"forwards"`
}

type discoveredAdoptResolved struct {
	discoveredAdoptParams
	RouteID     int64 `json:"route_id,omitempty"`
	CreateEntry bool  `json:"create_entry"`
}

func (o *DiscoveredLinkAdopt) Plan(ctx context.Context, q *db.Queries, raw json.RawMessage) (*change.Draft, error) {
	p, err := decode[discoveredAdoptParams](raw)
	if err != nil {
		return nil, err
	}
	if p.CandidateID == "" || p.RouteCode == "" || p.LandingNodeID <= 0 || len(p.Forwards) == 0 {
		return nil, apierr.BadRequest("invalid_discovered_link", "候选链路缺少候选 ID、落地节点或转发跳")
	}
	if len(p.RouteCode) > 120 {
		return nil, apierr.BadRequest("invalid_route_code", "候选线路代号过长")
	}
	if routeRow, routeErr := q.GetRouteByCode(ctx, p.RouteCode); routeErr == nil {
		return nil, apierr.Conflict("discovered_link_adopted", "候选链路已认领为线路 %s", routeRow.Code)
	} else if !store.IsNotFound(routeErr) {
		return nil, routeErr
	}
	node, err := q.GetNode(ctx, p.LandingNodeID)
	if store.IsNotFound(err) {
		return nil, apierr.NotFound("landing_node_not_found", "落地节点 %d 不存在", p.LandingNodeID)
	}
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(p.Forwards))
	for _, f := range p.Forwards {
		if f.MachineID <= 0 || f.ListenPort < 1 || f.ListenPort > 65535 || f.TargetPort < 1 || f.TargetPort > 65535 {
			return nil, apierr.BadRequest("invalid_discovered_forward", "候选转发参数不合法")
		}
		ids = append(ids, f.MachineID)
	}
	machines, err := q.ListMachinesByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	uniqueIDs := map[int64]bool{}
	for _, id := range ids {
		uniqueIDs[id] = true
	}
	if len(machines) != len(uniqueIDs) {
		return nil, apierr.NotFound("forward_machine_not_found", "候选链路中的机器已经不存在")
	}
	byID := map[int64]db.Machine{}
	for _, machine := range machines {
		byID[machine.ID] = machine
	}
	for _, f := range p.Forwards {
		if _, ok := byID[f.MachineID]; !ok {
			return nil, apierr.NotFound("forward_machine_not_found", "候选链路机器 %d 不存在", f.MachineID)
		}
	}
	entries, err := q.ListNodeEntries(ctx, node.ID)
	if err != nil {
		return nil, err
	}
	if p.EntryID == 0 {
		for _, entry := range entries {
			if relay.EntryKind(entry) == relay.KindCustom && entry.Address == p.EntryAddress && int(entry.Port) == p.EntryPort {
				if p.EntryID != 0 {
					return nil, apierr.Conflict("entry_mapping_required", "多个自定义入口匹配，请显式指定 entry_id")
				}
				p.EntryID = entry.ID
			}
		}
	}
	createEntry := p.EntryID == 0
	if !createEntry {
		entry, err := q.GetEntry(ctx, p.EntryID)
		if store.IsNotFound(err) || (err == nil && entry.NodeID != node.ID) {
			return nil, apierr.NotFound("entry_not_found", "节点 %s 没有入口 %d", node.Code, p.EntryID)
		}
		if err != nil {
			return nil, err
		}
		if entry.RouteID != nil || relay.EntryKind(entry) != relay.KindCustom {
			return nil, apierr.Conflict("entry_not_custom", "只能认领未绑定线路的自定义入口；已绑定或直连入口不能覆盖")
		}
		if entry.Enabled {
			createEntry = true
		}
	}
	forwards, err := q.ListForwards(ctx)
	if err != nil {
		return nil, err
	}
	for _, want := range p.Forwards {
		for _, existing := range forwards {
			if existing.MachineID == want.MachineID && int(existing.ListenPort) == want.ListenPort {
				return nil, apierr.Conflict("port_taken", "机器 %s 的端口 %d 已登记转发 mode=%s", byID[want.MachineID].Host, want.ListenPort, existing.Mode)
			}
		}
	}
	var targets []change.Target
	targets = append(targets, nodeTarget(node))
	for _, machine := range machines {
		targets = append(targets, machineTarget(machine))
	}
	resolved := discoveredAdoptResolved{discoveredAdoptParams: *p, CreateEntry: createEntry}
	return &change.Draft{
		Summary: fmt.Sprintf("零中断认领已存在的手动链路 %s", p.RouteName),
		Steps: []string{
			"登记线路与手写 manual forwards，不向机器下发或修改任何转发规则",
			"标记前置/落地机器角色；已有入口绑定后保持订阅地址、端口和套餐订阅不变",
			"新建停用的 manual 入口；已启用的自定义入口保持原样，避免改变用户订阅",
		},
		Diff:     []change.DiffEntry{{Field: "managed_forward_rules", Before: "unchanged", After: "unchanged"}, {Field: "subscription", Before: "unchanged", After: "unchanged"}},
		Targets:  targets,
		Resolved: resolved,
	}, nil
}

func (o *DiscoveredLinkAdopt) Apply(ctx context.Context, q *db.Queries, raw json.RawMessage) (any, error) {
	p, err := decode[discoveredAdoptResolved](raw)
	if err != nil {
		return nil, err
	}
	route, err := q.CreateRoute(ctx, db.CreateRouteParams{Code: p.RouteCode, Name: p.RouteName, Hops: forwardMachineIDs(p.Forwards), EntryPeers: []int64{}})
	if isUniqueViolation(err) {
		return nil, apierr.Conflict("discovered_link_adopted", "候选链路已被另一请求认领")
	}
	if err != nil {
		return nil, err
	}
	entryID := p.EntryID
	if p.CreateEntry {
		if err := ensureDirectEntry(ctx, q, plannedEntry{NodeID: p.LandingNodeID, RouteID: &route.ID}); err != nil {
			return nil, err
		}
		entry, err := q.CreateEntry(ctx, db.CreateEntryParams{NodeID: p.LandingNodeID, RouteID: &route.ID,
			Name: p.RouteName, Address: p.EntryAddress, Port: int32(p.EntryPort), Enabled: false})
		if err != nil {
			return nil, err
		}
		entryID = entry.ID
	} else if err := q.SetEntryRoute(ctx, db.SetEntryRouteParams{ID: entryID, RouteID: &route.ID}); err != nil {
		return nil, err
	}
	for index, forward := range p.Forwards {
		_, err := q.CreateForward(ctx, db.CreateForwardParams{EntryID: entryID, Hop: int32(index), MachineID: forward.MachineID,
			ListenPort: int32(forward.ListenPort), PublicPort: int32(forward.PublicPort), TargetHost: forward.TargetHost,
			TargetPort: int32(forward.TargetPort), TargetIp: literalIP(forward.TargetHost), Mode: "manual"})
		if isUniqueViolation(err) {
			return nil, apierr.Conflict("port_taken", "机器 %s 的端口 %d 已登记过转发", forward.Machine, forward.ListenPort)
		}
		if err != nil {
			return nil, err
		}
	}
	roles := map[string][]string{}
	if len(p.Forwards) > 0 {
		roles[p.Forwards[0].Machine] = append(roles[p.Forwards[0].Machine], "front")
	}
	if node, err := q.GetNode(ctx, p.LandingNodeID); err == nil {
		roles[node.Host] = append(roles[node.Host], "landing")
	} else {
		return nil, err
	}
	for host, add := range roles {
		if err := q.LockMachineRoleHost(ctx, host); err != nil {
			return nil, err
		}
		current := []string{}
		if row, err := q.GetMachineRoles(ctx, host); err == nil {
			current = row.Roles
		} else if !store.IsNotFound(err) {
			return nil, err
		}
		for _, role := range add {
			if !slices.Contains(current, role) {
				current = append(current, role)
			}
		}
		current, _ = normalizeMachineRoles(current)
		if _, err := q.SetMachineRoles(ctx, db.SetMachineRolesParams{Host: host, Roles: current}); err != nil {
			return nil, err
		}
	}
	return map[string]any{"route_id": route.ID, "entry_id": entryID, "status": "adopted", "subscription_changed": false, "rules_applied": false}, nil
}

func forwardMachineIDs(forwards []discoveredForward) []int64 {
	ids := make([]int64, 0, len(forwards))
	for _, forward := range forwards {
		ids = append(ids, forward.MachineID)
	}
	return ids
}

func literalIP(host string) string {
	if net.ParseIP(host) == nil {
		return ""
	}
	return host
}
