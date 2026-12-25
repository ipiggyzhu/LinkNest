package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/ipiggyzhu/linknest/server/internal/apierr"
	"github.com/ipiggyzhu/linknest/server/internal/change"
	"github.com/ipiggyzhu/linknest/server/internal/store"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
)

// MachineLink connects one front machine to the selected nodes hosted by a landing machine.
type MachineLink struct{ d *Deps }

func (*MachineLink) Kind() string      { return "machine.link" }
func (*MachineLink) Risk() change.Risk { return change.Normal }

type machineLinkParams struct {
	FrontMachine   string `json:"front_machine"`
	LandingMachine string `json:"landing_machine"`
	Nodes          []Ref  `json:"nodes"`
	Name           string `json:"name"`
}

type machineLinkResolved struct {
	FrontMachineID int64          `json:"front_machine_id"`
	FrontMachine   string         `json:"front_machine"`
	LandingMachine string         `json:"landing_machine"`
	RouteID        int64          `json:"route_id,omitempty"`
	RouteCode      string         `json:"route_code"`
	RouteName      string         `json:"route_name"`
	CreateRoute    bool           `json:"create_route"`
	Entries        []plannedEntry `json:"entries"`
}

func machineHasRole(ctx context.Context, q *db.Queries, host, role string) (bool, error) {
	row, err := q.GetMachineRoles(ctx, host)
	if store.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return slices.Contains(row.Roles, role), nil
}

func (o *MachineLink) Plan(ctx context.Context, q *db.Queries, raw json.RawMessage) (*change.Draft, error) {
	p, err := decode[machineLinkParams](raw)
	if err != nil {
		return nil, err
	}
	frontHost := strings.TrimSpace(p.FrontMachine)
	landingHost := strings.TrimSpace(p.LandingMachine)
	if frontHost == "" || landingHost == "" {
		return nil, apierr.BadRequest("missing_machine", "front_machine 和 landing_machine 都必填")
	}
	if frontHost == landingHost {
		return nil, apierr.BadRequest("same_machine_link", "前置机和落地机不能是同一台机器")
	}
	front, err := q.GetMachineByHost(ctx, frontHost)
	if store.IsNotFound(err) {
		return nil, apierr.NotFound("machine_not_found", "前置机 %s 尚未登记", frontHost).
			WithHint("先用 GET /api/v1/machines 确认机器名")
	}
	if err != nil {
		return nil, err
	}
	if front.TokenHash == nil {
		return nil, apierr.Conflict("machine_not_enrolled", "前置机 %s 尚未接入 linknest-node", frontHost).
			WithHint("先接入 linknest-node，并为机器配置可分配端口段")
	}
	if ok, err := machineHasRole(ctx, q, frontHost, "front"); err != nil {
		return nil, err
	} else if !ok {
		return nil, apierr.Conflict("front_role_required", "机器 %s 没有前置标签", frontHost).
			WithHint("先用 PATCH /api/v1/machines/%s/roles 设置 front 标签", frontHost)
	}
	if ok, err := machineHasRole(ctx, q, landingHost, "landing"); err != nil {
		return nil, err
	} else if !ok {
		return nil, apierr.Conflict("landing_role_required", "机器 %s 没有落地标签", landingHost).
			WithHint("先用 PATCH /api/v1/machines/%s/roles 设置 landing 标签", landingHost)
	}

	nodes, err := machineLinkNodes(ctx, q, landingHost, p.Nodes)
	if err != nil {
		return nil, err
	}
	code := machineLinkCode(frontHost, landingHost)
	name := strings.TrimSpace(p.Name)
	if name == "" {
		name = frontHost + " → " + landingHost
	}
	route, routeErr := q.GetRouteByCode(ctx, code)
	createRoute := store.IsNotFound(routeErr)
	if routeErr != nil && !createRoute {
		return nil, routeErr
	}
	if createRoute {
		route = db.Route{Code: code, Name: name, Hops: []int64{front.ID}}
	} else if !slices.Equal(route.Hops, []int64{front.ID}) || len(route.EntryPeers) != 0 {
		return nil, apierr.Conflict("machine_link_route_conflict", "机器连线对应的线路代号 %s 已被其他线路占用", code)
	}
	occ := newOccupancy()
	resolved := machineLinkResolved{
		FrontMachineID: front.ID, FrontMachine: frontHost, LandingMachine: landingHost,
		RouteID: route.ID, RouteCode: code, RouteName: route.Name, CreateRoute: createRoute,
	}
	targets := []change.Target{machineTarget(front)}
	if !createRoute {
		targets = append(targets, routeTarget(route))
	}
	if landing, err := q.GetMachineByHost(ctx, landingHost); err == nil {
		targets = append(targets, machineTarget(landing))
	} else if !store.IsNotFound(err) {
		return nil, err
	}
	var steps, skipped []string
	nodeIDs := []int64{}
	for _, n := range nodes {
		entries, err := q.ListNodeEntries(ctx, n.ID)
		if err != nil {
			return nil, err
		}
		if !createRoute && nodeHasRouteEntry(entries, route.ID) {
			skipped = append(skipped, n.Name)
			continue
		}
		pe, err := planRelayEntry(ctx, q, occ, n, route, []db.Machine{front})
		if err != nil {
			return nil, err
		}
		pe.Sort = int(n.Sort)
		resolved.Entries = append(resolved.Entries, pe)
		nodeIDs = append(nodeIDs, n.ID)
		targets = append(targets, nodeTarget(n))
		steps = append(steps, fmt.Sprintf("%s：%s", n.Name, describeForwards(pe.Forwards)))
	}
	if len(resolved.Entries) == 0 {
		return nil, apierr.Conflict("machine_link_exists", "前置机 %s 到落地机 %s 的所选节点已经全部连通", frontHost, landingHost)
	}
	users, err := q.CountUsersSeeingNewEntries(ctx, nodeIDs)
	if err != nil {
		return nil, err
	}
	if len(skipped) > 0 {
		steps = append(steps, fmt.Sprintf("跳过已有这条线路入口的节点：%s", strings.Join(skipped, "、")))
	}
	steps = append([]string{fmt.Sprintf("建立线路 %s：%s → %s", name, frontHost, landingHost)}, steps...)
	steps = append(steps, fmt.Sprintf("自动创建 %d 个入口，最多影响 %d 名用户；前置机应用转发后入口生效", len(resolved.Entries), users))
	return &change.Draft{
		Summary:  fmt.Sprintf("连接前置机 %s 与落地机 %s", frontHost, landingHost),
		Steps:    steps,
		Diff:     []change.DiffEntry{{Field: "机器连线", Before: nil, After: resolved}},
		Impact:   change.Impact{Users: users, Nodes: len(resolved.Entries)},
		Targets:  targets,
		Resolved: resolved,
	}, nil
}

func nodeHasRouteEntry(entries []db.NodeEntry, routeID int64) bool {
	if routeID <= 0 {
		return false
	}
	for _, entry := range entries {
		if entry.RouteID != nil && *entry.RouteID == routeID {
			return true
		}
	}
	return false
}

func machineLinkNodes(ctx context.Context, q *db.Queries, landing string, refs []Ref) ([]db.Node, error) {
	if len(refs) == 0 {
		all, err := q.ListNodes(ctx)
		if err != nil {
			return nil, err
		}
		nodes := make([]db.Node, 0)
		for _, n := range all {
			if n.Host == landing {
				nodes = append(nodes, n)
			}
		}
		if len(nodes) == 0 {
			return nil, apierr.Conflict("landing_has_no_nodes", "落地机 %s 上没有可连接的节点", landing).
				WithHint("先创建或迁移节点到这台机器，再连接前置机")
		}
		return nodes, nil
	}
	nodes := make([]db.Node, 0, len(refs))
	seen := map[int64]bool{}
	for _, ref := range refs {
		n, err := findNode(ctx, q, ref)
		if err != nil {
			return nil, err
		}
		if n.Host != landing {
			return nil, apierr.BadRequest("node_not_on_landing_machine", "节点 %s 不在落地机 %s 上", n.Name, landing)
		}
		if seen[n.ID] {
			return nil, apierr.BadRequest("duplicate_link_node", "节点 %s 被重复指定", n.Name)
		}
		seen[n.ID] = true
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func (o *MachineLink) Apply(ctx context.Context, q *db.Queries, raw json.RawMessage) (any, error) {
	p, err := decode[machineLinkResolved](raw)
	if err != nil {
		return nil, err
	}
	roleHosts := []string{p.FrontMachine, p.LandingMachine}
	slices.Sort(roleHosts)
	rolesByHost := make(map[string][]string, len(roleHosts))
	for _, host := range roleHosts {
		roles, err := lockMachineRoles(ctx, q, host)
		if err != nil {
			return nil, err
		}
		rolesByHost[host] = roles
	}
	if !slices.Contains(rolesByHost[p.FrontMachine], "front") {
		return nil, apierr.Conflict("front_role_required", "机器 %s 的前置标签在预演后已移除", p.FrontMachine)
	}
	if !slices.Contains(rolesByHost[p.LandingMachine], "landing") {
		return nil, apierr.Conflict("landing_role_required", "机器 %s 的落地标签在预演后已移除", p.LandingMachine)
	}
	routeID := p.RouteID
	if p.CreateRoute {
		route, err := q.CreateRoute(ctx, db.CreateRouteParams{
			Code: p.RouteCode, Name: p.RouteName, Hops: []int64{p.FrontMachineID}, EntryPeers: []int64{}, EntryAddress: "",
		})
		if isUniqueViolation(err) {
			return nil, apierr.Conflict("machine_link_race", "线路 %s 在预演后已被创建", p.RouteCode).WithHint("重新预演这条连线")
		}
		if err != nil {
			return nil, err
		}
		routeID = route.ID
	}
	entryIDs := make([]int64, 0, len(p.Entries))
	for _, planned := range p.Entries {
		planned.RouteID = &routeID
		if err := ensureDirectEntry(ctx, q, planned); err != nil {
			return nil, err
		}
		entry, err := applyPlannedEntry(ctx, q, planned)
		if err != nil {
			return nil, err
		}
		entryIDs = append(entryIDs, entry.ID)
	}
	return map[string]any{"route_id": routeID, "route_code": p.RouteCode, "entry_ids": entryIDs}, nil
}
