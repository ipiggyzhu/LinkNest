package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ipiggyzhu/linknest/server/internal/apierr"
	"github.com/ipiggyzhu/linknest/server/internal/change"
	"github.com/ipiggyzhu/linknest/server/internal/relay"
	"github.com/ipiggyzhu/linknest/server/internal/store"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
)

type discoveredLinkView struct {
	ID               string                  `json:"id"`
	Status           string                  `json:"status"`
	RouteCode        string                  `json:"route_code"`
	RouteID          *int64                  `json:"route_id,omitempty"`
	FrontMachine     string                  `json:"front_machine"`
	FrontMachineID   int64                   `json:"front_machine_id"`
	ListenPort       int                     `json:"listen_port"`
	PublicPort       int                     `json:"public_port"`
	Protocol         string                  `json:"protocol"`
	Hops             []discoveredLinkHopView `json:"hops"`
	LandingMachine   string                  `json:"landing_machine,omitempty"`
	LandingMachineID int64                   `json:"landing_machine_id,omitempty"`
	LandingNodeID    int64                   `json:"landing_node_id,omitempty"`
	LandingNode      string                  `json:"landing_node,omitempty"`
	ExternalTarget   bool                    `json:"external_target"`
	Problem          string                  `json:"problem,omitempty"`
	Conflicts        []string                `json:"conflicts,omitempty"`
	RawEvidence      []string                `json:"raw_evidence"`
	EntryAddress     string                  `json:"entry_address"`
	EntryPort        int                     `json:"entry_port"`
	ScannedAt        time.Time               `json:"scanned_at"`
}

type discoveredLinkHopView struct {
	MachineID  int64  `json:"machine_id"`
	Machine    string `json:"machine"`
	ListenPort int    `json:"listen_port"`
	PublicPort int    `json:"public_port"`
	Protocol   string `json:"protocol"`
	TargetHost string `json:"target_host"`
	TargetPort int    `json:"target_port"`
	Source     string `json:"source"`
}

type unparsedEvidenceView struct {
	Machine   string    `json:"machine"`
	ScannedAt time.Time `json:"scanned_at"`
	Raw       string    `json:"raw"`
}

type discoveredLinksResponse struct {
	Items            []discoveredLinkView   `json:"items"`
	UnparsedEvidence []unparsedEvidenceView `json:"unparsed_evidence"`
}

type discoveredAdoptRequest struct {
	DryRun        bool   `json:"dry_run"`
	LandingNodeID int64  `json:"landing_node_id,omitempty"`
	EntryID       int64  `json:"entry_id,omitempty"`
	TargetHost    string `json:"target_host,omitempty"`
	TargetPort    int    `json:"target_port,omitempty"`
}

func (s *Server) discoveredLinks(c *gin.Context) {
	result, err := s.buildDiscoveredLinks(c)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, result)
}

func (s *Server) discoveredLinkAdopt(c *gin.Context) {
	var request discoveredAdoptRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&request); err != nil {
			fail(c, apierr.BadRequest("invalid_json", "请求体不是合法 JSON：%v", err))
			return
		}
	}
	if c.Query("dry_run") == "true" || c.Query("dry_run") == "1" {
		request.DryRun = true
	}
	links, err := s.buildDiscoveredLinks(c)
	if err != nil {
		fail(c, err)
		return
	}
	var candidate *discoveredLinkView
	for i := range links.Items {
		if links.Items[i].ID == c.Param("id") {
			candidate = &links.Items[i]
			break
		}
	}
	if candidate == nil {
		fail(c, apierr.NotFound("discovered_link_not_found", "发现候选 %s 不存在", c.Param("id")))
		return
	}
	if candidate.Status == "adopted" {
		ok(c, gin.H{"status": "already_adopted", "route_id": candidate.RouteID, "candidate_id": candidate.ID, "subscription_changed": false})
		return
	}
	if request.LandingNodeID != 0 {
		candidate, err = s.correctDiscoveredLink(c, *candidate, request)
		if err != nil {
			fail(c, err)
			return
		}
	}
	if candidate.LandingNodeID == 0 {
		code := "unresolved_target"
		if candidate.ExternalTarget {
			code = "external_target"
		}
		fail(c, apierr.Conflict(code, "候选链路未匹配到系统内落地节点：%s", candidate.Problem).
			WithHint("在请求中提供 landing_node_id；可选提供 target_host、target_port 纠正末跳"))
		return
	}
	if len(candidate.Hops) == 0 {
		fail(c, apierr.Conflict("unparsed_link", "候选没有可登记的转发跳"))
		return
	}
	forwards := make([]map[string]any, 0, len(candidate.Hops))
	for _, hop := range candidate.Hops {
		forwards = append(forwards, map[string]any{"machine_id": hop.MachineID, "machine": hop.Machine, "listen_port": hop.ListenPort,
			"public_port": hop.PublicPort, "target_host": hop.TargetHost, "target_port": hop.TargetPort})
	}
	params, _ := json.Marshal(map[string]any{
		"candidate_id": candidate.ID, "route_code": candidate.RouteCode, "route_name": fmt.Sprintf("%s → %s", candidate.FrontMachine, candidate.LandingNode),
		"landing_node_id": candidate.LandingNodeID, "entry_id": request.EntryID, "entry_address": candidate.EntryAddress,
		"entry_port": candidate.EntryPort, "forwards": forwards,
	})
	actor := getPrincipal(c).actor()
	if request.DryRun {
		plan, err := s.d.Engine.Preview(c, actor, "discovered_link.adopt", params)
		if err != nil {
			fail(c, err)
			return
		}
		ok(c, plan)
		return
	}
	plan, err := s.d.Engine.Execute(c, actor, "discovered_link.adopt", params)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(change.StatusCode(plan), plan)
}

func (s *Server) discoveredLinkManaged(c *gin.Context) {
	var request struct {
		DryRun bool `json:"dry_run"`
	}
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&request); err != nil {
			fail(c, apierr.BadRequest("invalid_json", "请求体不是合法 JSON：%v", err))
			return
		}
	}
	if c.Query("dry_run") == "true" || c.Query("dry_run") == "1" {
		request.DryRun = true
	}
	links, err := s.buildDiscoveredLinks(c)
	if err != nil {
		fail(c, err)
		return
	}
	var candidate *discoveredLinkView
	for i := range links.Items {
		if links.Items[i].ID == c.Param("id") {
			candidate = &links.Items[i]
			break
		}
	}
	if candidate == nil {
		fail(c, apierr.NotFound("discovered_link_not_found", "发现候选 %s 不存在", c.Param("id")))
		return
	}
	if candidate.Status != "adopted" || candidate.RouteID == nil || candidate.LandingNodeID == 0 {
		fail(c, apierr.Conflict("manual_route_required", "只能托管化已经认领的 manual 链路"))
		return
	}
	if managed, err := s.discoveredManagedEntry(c, candidate.LandingNodeID, *candidate.RouteID); err != nil {
		fail(c, err)
		return
	} else if managed != nil {
		ok(c, managed)
		return
	}
	params, _ := json.Marshal(map[string]any{
		"candidate_id":  candidate.ID,
		"route_id":      *candidate.RouteID,
		"node_id":       candidate.LandingNodeID,
		"entry_address": candidate.EntryAddress,
		"entry_port":    candidate.EntryPort,
	})
	actor := getPrincipal(c).actor()
	if request.DryRun {
		plan, err := s.d.Engine.Preview(c, actor, "discovered_link.managed", params)
		if err != nil {
			fail(c, err)
			return
		}
		ok(c, plan)
		return
	}
	plan, err := s.d.Engine.Execute(c, actor, "discovered_link.managed", params)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(change.StatusCode(plan), plan)
}

func (s *Server) discoveredManagedEntry(ctx context.Context, nodeID, routeID int64) (gin.H, error) {
	entries, err := s.d.Store.Queries.ListNodeEntries(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	manualEntryIDs := make([]int64, 0)
	var managedEntry *db.NodeEntry
	var managedForwards []db.Forward
	for _, entry := range entries {
		if entry.RouteID == nil || *entry.RouteID != routeID {
			continue
		}
		forwards, err := s.d.Store.Queries.ListEntryForwards(ctx, entry.ID)
		if err != nil {
			return nil, err
		}
		managed := false
		manual := false
		for _, forward := range forwards {
			managed = managed || forward.Mode != "manual"
			manual = manual || forward.Mode == "manual"
		}
		if manual {
			manualEntryIDs = append(manualEntryIDs, entry.ID)
		}
		if managed && managedEntry == nil {
			managedEntry = &entry
			managedForwards = forwards
		}
	}
	if managedEntry != nil {
		first := db.Forward{}
		if len(managedForwards) > 0 {
			first = managedForwards[0]
		}
		manualEntryURLs := make([]string, 0, len(manualEntryIDs))
		for _, manualEntryID := range manualEntryIDs {
			manualEntryURLs = append(manualEntryURLs, fmt.Sprintf("POST /api/v1/nodes/%d/entries/%d:enable", nodeID, manualEntryID))
		}
		return gin.H{
			"status": "already_managed", "route_id": routeID, "managed_entry_id": managedEntry.ID,
			"manual_entry_ids": manualEntryIDs, "listen_port": first.ListenPort, "public_port": first.PublicPort,
			"rollback": gin.H{
				"disable_managed_entry":        fmt.Sprintf("POST /api/v1/nodes/%d/entries/%d:disable", nodeID, managedEntry.ID),
				"enable_manual_entries":        manualEntryIDs,
				"enable_manual_entry_urls":     manualEntryURLs,
				"manual_entry_enable_template": fmt.Sprintf("POST /api/v1/nodes/%d/entries/{entry_id}:enable", nodeID),
				"old_manual_forwarding":        "未自动停止或删除；是否停用旧系统中的转发规则由用户决定",
			},
		}, nil
	}
	return nil, nil
}

func (s *Server) correctDiscoveredLink(c *gin.Context, candidate discoveredLinkView, request discoveredAdoptRequest) (*discoveredLinkView, error) {
	node, err := s.d.Store.GetNode(c, request.LandingNodeID)
	if store.IsNotFound(err) {
		return nil, apierr.NotFound("landing_node_not_found", "落地节点 %d 不存在", request.LandingNodeID)
	}
	if err != nil {
		return nil, err
	}
	if len(candidate.Hops) == 0 {
		return nil, apierr.Conflict("unparsed_link", "没有可修正的转发跳")
	}
	targetHost := request.TargetHost
	if targetHost == "" {
		targetHost = node.Address
	}
	targetPort := request.TargetPort
	if targetPort == 0 {
		targetPort = int(node.ServerPort)
		if targetPort == 0 {
			targetPort = int(node.Port)
		}
	}
	if targetHost == "" || targetPort < 1 || targetPort > 65535 {
		return nil, apierr.BadRequest("invalid_landing_mapping", "纠正落地映射需要有效 target_host 与 target_port")
	}
	last := &candidate.Hops[len(candidate.Hops)-1]
	last.TargetHost, last.TargetPort = targetHost, targetPort
	candidate.LandingNodeID, candidate.LandingNode, candidate.Problem = node.ID, node.Name, ""
	candidate.ExternalTarget = false
	machine, err := s.d.Store.GetMachineByHost(c, node.Host)
	if err == nil {
		candidate.LandingMachine, candidate.LandingMachineID = machine.Host, machine.ID
	} else if !store.IsNotFound(err) {
		return nil, err
	}
	return &candidate, nil
}

func (s *Server) buildDiscoveredLinks(ctx context.Context) (discoveredLinksResponse, error) {
	q := s.d.Store.Queries
	rows, err := q.ListDiscoverySnapshots(ctx)
	if err != nil {
		return discoveredLinksResponse{}, err
	}
	machines, err := q.ListMachines(ctx)
	if err != nil {
		return discoveredLinksResponse{}, err
	}
	nodes, err := q.ListNodes(ctx)
	if err != nil {
		return discoveredLinksResponse{}, err
	}
	routes, err := q.ListRoutes(ctx)
	if err != nil {
		return discoveredLinksResponse{}, err
	}
	entries, err := q.ListEntries(ctx)
	if err != nil {
		return discoveredLinksResponse{}, err
	}
	forwards, err := q.ListForwards(ctx)
	if err != nil {
		return discoveredLinksResponse{}, err
	}
	machineByHost := map[string]db.Machine{}
	machineByID := map[int64]db.Machine{}
	addresses := map[string][]string{}
	for _, machine := range machines {
		machineByHost[machine.Host], machineByID[machine.ID] = machine, machine
		addresses[machine.Host] = append(addresses[machine.Host], machine.Host)
		if address := relay.Address(machine); address != "" {
			addresses[machine.Host] = append(addresses[machine.Host], address)
		}
		if machine.TolatoIp != "" {
			addresses[machine.Host] = append(addresses[machine.Host], machine.TolatoIp)
		}
	}
	snapshots := make([]relay.Snapshot, 0, len(rows))
	var unparsed []unparsedEvidenceView
	for _, row := range rows {
		snapshot := relay.ParseSnapshot(row.Host, row.Raw)
		snapshots = append(snapshots, snapshot)
		addresses[row.Host] = append(addresses[row.Host], snapshot.Addrs...)
		for _, evidence := range unparsedEvidence(row.Raw, snapshot.Rules) {
			unparsed = append(unparsed, unparsedEvidenceView{Machine: row.Host, ScannedAt: row.ScannedAt, Raw: evidence})
		}
	}
	landing := relay.Landing{}
	for _, node := range nodes {
		landing.Addrs = append(landing.Addrs, node.Address, node.Host)
		if node.Port > 0 {
			landing.Ports = append(landing.Ports, int(node.Port))
		}
		if node.ServerPort > 0 {
			landing.Ports = append(landing.Ports, int(node.ServerPort))
		}
		if machine, ok := machineByHost[node.Host]; ok {
			landing.Addrs = append(landing.Addrs, addresses[machine.Host]...)
		}
	}
	landing.Addrs = compactNonEmpty(landing.Addrs)
	landing.Ports = slices.Compact(landing.Ports)
	resolver := net.DefaultResolver
	items := []discoveredLinkView{}
	seen := map[string]bool{}
	for _, snapshot := range snapshots {
		machine, ok := machineByHost[snapshot.Machine]
		if !ok {
			continue
		}
		for _, rule := range snapshot.Rules {
			trace := relay.TraceRoute(ctx, resolver, snapshot.Machine, rule.From, snapshots, addresses, landing)
			if len(trace.Hops) == 0 {
				continue
			}
			candidate := discoveredLinkView{FrontMachine: snapshot.Machine, FrontMachineID: machine.ID, ListenPort: rule.From, PublicPort: relay.PublicPort(machine, rule.From),
				Protocol: rule.Protocol, Status: "needs_mapping", Hops: []discoveredLinkHopView{}, RawEvidence: []string{}, ScannedAt: newestScan(rows, snapshot.Machine),
				EntryAddress: relay.Address(machine), EntryPort: relay.PublicPort(machine, rule.From)}
			if candidate.Protocol == "" {
				candidate.Protocol = "tcp"
			}
			for _, hop := range trace.Hops {
				machine := machineByHost[hop.Machine]
				candidate.Hops = append(candidate.Hops, discoveredLinkHopView{MachineID: machine.ID, Machine: hop.Machine, ListenPort: hop.ListenPort,
					PublicPort: relay.PublicPort(machine, hop.ListenPort),
					Protocol:   hop.Rule.Protocol, TargetHost: hop.TargetHost, TargetPort: hop.TargetPort, Source: hop.Rule.Source})
				candidate.RawEvidence = append(candidate.RawEvidence, hop.Rule.Line)
			}
			last := trace.Hops[len(trace.Hops)-1]
			node, landingMachine := findLandingNode(ctx, resolver, nodes, machineByHost, addresses, last.TargetHost, last.TargetPort)
			if trace.Complete && node.ID != 0 {
				candidate.Status, candidate.LandingNodeID, candidate.LandingNode = "candidate", node.ID, node.Name
				candidate.LandingMachine = node.Host
				if landingMachine.ID != 0 {
					candidate.LandingMachineID = landingMachine.ID
				}
			} else {
				candidate.Problem = trace.Problem
				candidate.ExternalTarget = !targetBelongsToSystem(ctx, resolver, last.TargetHost, machineByHost, addresses, nodes)
			}
			canonical := linkCanonical(candidate)
			digest := sha256.Sum256([]byte(canonical))
			candidate.ID = hex.EncodeToString(digest[:12])
			candidate.RouteCode = "discovered-" + hex.EncodeToString(digest[:12])
			if seen[candidate.ID] {
				continue
			}
			seen[candidate.ID] = true
			if routeID := adoptedRoute(candidate, routes, entries, forwards); routeID != 0 {
				candidate.Status, candidate.RouteID = "adopted", &routeID
			}
			if candidate.Status != "adopted" {
				for _, hop := range candidate.Hops {
					for _, existing := range forwards {
						if existing.MachineID == hop.MachineID && int(existing.ListenPort) == hop.ListenPort {
							candidate.Conflicts = append(candidate.Conflicts, fmt.Sprintf("port_taken:%s:%d", hop.Machine, hop.ListenPort))
						}
					}
				}
			}
			items = append(items, candidate)
		}
	}
	slices.SortFunc(items, func(a, b discoveredLinkView) int { return strings.Compare(a.ID, b.ID) })
	return discoveredLinksResponse{Items: items, UnparsedEvidence: unparsed}, nil
}

func linkCanonical(link discoveredLinkView) string {
	var parts []string
	for _, hop := range link.Hops {
		parts = append(parts, fmt.Sprintf("%d:%d:%d:%s:%d:%s", hop.MachineID, hop.ListenPort, hop.PublicPort, hop.TargetHost, hop.TargetPort, hop.Protocol))
	}
	return strings.Join(parts, "|")
}

func newestScan(rows []db.DiscoverySnapshot, host string) time.Time {
	for _, row := range rows {
		if row.Host == host {
			return row.ScannedAt
		}
	}
	return time.Time{}
}

func findLandingNode(ctx context.Context, resolver relay.HostResolver, nodes []db.Node, machines map[string]db.Machine, addresses map[string][]string, host string, port int) (db.Node, db.Machine) {
	for _, node := range nodes {
		portsMatch := port == int(node.Port) || port == int(node.ServerPort)
		if !portsMatch || !hostMatches(ctx, resolver, host, append([]string{node.Address, node.Host}, addresses[node.Host]...)) {
			continue
		}
		return node, machines[node.Host]
	}
	return db.Node{}, db.Machine{}
}

func targetBelongsToSystem(ctx context.Context, resolver relay.HostResolver, host string, machines map[string]db.Machine, addresses map[string][]string, nodes []db.Node) bool {
	for machineHost := range machines {
		if hostMatches(ctx, resolver, host, addresses[machineHost]) {
			return true
		}
	}
	for _, node := range nodes {
		if hostMatches(ctx, resolver, host, []string{node.Address, node.Host}) {
			return true
		}
	}
	return false
}

func hostMatches(ctx context.Context, resolver relay.HostResolver, host string, choices []string) bool {
	if host == "" {
		return false
	}
	for _, choice := range choices {
		if choice == "" {
			continue
		}
		if strings.EqualFold(strings.Trim(choice, "[]"), strings.Trim(host, "[]")) {
			return true
		}
		hostIPs, hostErr := resolver.LookupHost(ctx, host)
		choiceIPs, choiceErr := resolver.LookupHost(ctx, choice)
		if hostErr == nil && choiceErr == nil {
			for _, a := range hostIPs {
				if slices.Contains(choiceIPs, a) {
					return true
				}
			}
		}
	}
	return false
}

func adoptedRoute(candidate discoveredLinkView, routes []db.Route, entries []db.NodeEntry, forwards []db.Forward) int64 {
	machineIDs := make([]int64, 0, len(candidate.Hops))
	for _, hop := range candidate.Hops {
		machineIDs = append(machineIDs, hop.MachineID)
	}
	byEntry := map[int64][]db.Forward{}
	for _, forward := range forwards {
		byEntry[forward.EntryID] = append(byEntry[forward.EntryID], forward)
	}
	for _, route := range routes {
		if route.Code == candidate.RouteCode {
			return route.ID
		}
		if !slices.Equal(route.Hops, machineIDs) {
			continue
		}
		for _, entry := range entries {
			if entry.RouteID == nil || *entry.RouteID != route.ID {
				continue
			}
			chain := byEntry[entry.ID]
			if len(chain) != len(candidate.Hops) {
				continue
			}
			slices.SortFunc(chain, func(a, b db.Forward) int { return int(a.Hop - b.Hop) })
			matched := true
			for i, hop := range candidate.Hops {
				f := chain[i]
				if f.Mode != "manual" || f.MachineID != hop.MachineID || int(f.ListenPort) != hop.ListenPort || int(f.PublicPort) != hop.PublicPort || f.TargetHost != hop.TargetHost || int(f.TargetPort) != hop.TargetPort {
					matched = false
					break
				}
			}
			if matched {
				return route.ID
			}
		}
	}
	return 0
}

func unparsedEvidence(raw string, rules []relay.Rule) []string {
	counts := map[string]int{}
	for _, rule := range rules {
		counts[rule.Source]++
	}
	sectionSources := map[string]string{"iptables": "iptables", "nft": "nft", "processes": "socat", "realm": "realm", "haproxy": "haproxy", "nginx": "nginx"}
	var result []string
	section, content := "", []string{}
	flush := func() {
		source := sectionSources[section]
		if source == "" || counts[source] > 0 || len(content) == 0 {
			return
		}
		joined := strings.Join(content, "\n")
		lower := strings.ToLower(joined)
		relevant := false
		switch section {
		case "iptables", "nft":
			relevant = strings.Contains(lower, "dnat") || strings.Contains(lower, "redirect")
		case "processes":
			relevant = strings.Contains(lower, "socat") || strings.Contains(lower, "gost") || strings.Contains(lower, "realm") || strings.Contains(lower, "haproxy") || strings.Contains(lower, "nginx")
		case "realm":
			relevant = strings.Contains(lower, "listen") || strings.Contains(lower, "remote")
		case "haproxy":
			relevant = strings.Contains(lower, "bind ") || strings.Contains(lower, "server ")
		case "nginx":
			relevant = strings.Contains(lower, "listen ") || strings.Contains(lower, "proxy_pass")
		}
		if relevant {
			result = append(result, "### "+section+"\n"+joined)
		}
	}
	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(line, "### ") {
			flush()
			section = strings.TrimSpace(strings.TrimPrefix(line, "### "))
			content = nil
			continue
		}
		if section != "" {
			content = append(content, line)
		}
	}
	flush()
	if len(rules) == 0 && len(result) == 0 && strings.TrimSpace(raw) != "" {
		return []string{raw}
	}
	return result
}

func compactNonEmpty(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		if value != "" && !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}

var _ = json.Valid
