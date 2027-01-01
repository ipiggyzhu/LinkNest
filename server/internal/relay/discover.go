package relay

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// 链路发现：从入口的第一跳出发，读取每台机器的 DNAT 规则（iptables / nftables）和 socat 进程，逐跳追到落地节点。
//
// LinkNest 不调用 tolato 的远程执行（见设计文档「与 tolato 的集成」）。采集命令由 LinkNest 生成（DiscoverCommand），
// 只读，由 Agent 经 tolato exec 在每台机器上执行，把输出交回 LinkNest 解析。结果交给运营者确认后登记为 manual 转发。

// DiscoverCommand 是在机器上采集转发现状的只读命令：本机地址、nat 表、nftables 规则集、socat 进程。
// 每段输出前有一行 ### <段名>，便于解析；任何一步失败都不影响其他段。
const DiscoverCommand = `echo '### addr'; ip -o addr show 2>/dev/null | awk '{print $4}'; ` +
	`echo '### iptables'; (iptables-save -t nat 2>/dev/null || true); ` +
	`echo '### nft'; (nft list ruleset 2>/dev/null || true); ` +
	`echo '### socat'; (ps -eo args 2>/dev/null | grep '^socat' || true)`

// Rule 是机器上的一条转发：本机端口段（DNAT 时可能是一段）转到下一跳。TargetPort 为 0 表示端口不变（整段 DNAT）。
type Rule struct {
	Source     string `json:"source"` // iptables / nft / socat
	Protocol   string `json:"protocol,omitempty"`
	From       int    `json:"from"`
	To         int    `json:"to"`
	TargetHost string `json:"target_host"`
	TargetPort int    `json:"target_port"`
	Line       string `json:"line"`
}

func (r Rule) match(port int) bool { return port >= r.From && port <= r.To }

func (r Rule) target(port int) int {
	if r.TargetPort == 0 {
		return port
	}
	if r.To > r.From {
		// 整段映射到另一段起点
		return r.TargetPort + (port - r.From)
	}
	return r.TargetPort
}

// Snapshot 是一台机器的转发现状。
type Snapshot struct {
	Machine string   `json:"machine"`
	Addrs   []string `json:"addrs"`
	Rules   []Rule   `json:"rules"`
}

var (
	reDport   = regexp.MustCompile(`--dport\s+(\d+)(?::(\d+))?`)
	reToDest  = regexp.MustCompile(`--to-destination\s+([0-9a-fA-F.:\[\]]+?)(?::(\d+)(?:-\d+)?)?(?:\s|$)`)
	reNftPort = regexp.MustCompile(`dport\s+(?:\{\s*)?(\d+)(?:-(\d+))?`)
	reNftDnat = regexp.MustCompile(`dnat\s+(?:ip\s+)?to\s+([0-9.]+)(?::(\d+))?`)
	reSocatIn = regexp.MustCompile(`(?i)(?:TCP|UDP)[46]?-LISTEN:(\d+)`)
	reSocatTo = regexp.MustCompile(`(?i)(?:TCP|UDP)[46]?:([^:,\s]+):(\d+)`)
)

// ParseSnapshot 解析 DiscoverCommand 的输出。
func ParseSnapshot(machine, out string) Snapshot {
	snap := Snapshot{Machine: machine}
	section := ""
	var haproxy, nginx, realm []string
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "### ") {
			section = strings.TrimPrefix(line, "### ")
			continue
		}
		if line == "" {
			continue
		}
		switch section {
		case "addr":
			if ip, _, err := net.ParseCIDR(line); err == nil {
				snap.Addrs = append(snap.Addrs, ip.String())
			}
		case "iptables":
			if r, ok := parseIptables(line); ok {
				snap.Rules = append(snap.Rules, r)
			}
		case "nft":
			if r, ok := parseNft(line); ok {
				snap.Rules = append(snap.Rules, r)
			}
		case "socat":
			if r, ok := parseSocat(line); ok {
				snap.Rules = append(snap.Rules, r)
			}
		case "processes":
			if r, ok := parseProcess(line); ok {
				snap.Rules = append(snap.Rules, r)
			}
		case "realm":
			realm = append(realm, line)
		case "haproxy":
			haproxy = append(haproxy, line)
		case "nginx":
			nginx = append(nginx, line)
		}
	}
	snap.Rules = append(snap.Rules, parseRealm(realm)...)
	snap.Rules = append(snap.Rules, parseHAProxy(haproxy)...)
	snap.Rules = append(snap.Rules, parseNginx(nginx)...)
	return snap
}

func parseIptables(line string) (Rule, bool) {
	if !strings.HasPrefix(line, "-A ") || !strings.Contains(line, "DNAT") {
		return Rule{}, false
	}
	p := reDport.FindStringSubmatch(line)
	d := reToDest.FindStringSubmatch(line)
	if p == nil || d == nil {
		return Rule{}, false
	}
	from, _ := strconv.Atoi(p[1])
	to := from
	if p[2] != "" {
		to, _ = strconv.Atoi(p[2])
	}
	tp, _ := strconv.Atoi(d[2])
	protocol := "tcp"
	if strings.Contains(line, " -p udp ") || strings.Contains(line, " -p udp\t") {
		protocol = "udp"
	}
	return Rule{Source: "iptables", Protocol: protocol, From: from, To: to, TargetHost: strings.Trim(d[1], "[]"), TargetPort: tp, Line: line}, true
}

func parseNft(line string) (Rule, bool) {
	if !strings.Contains(line, "dnat") {
		return Rule{}, false
	}
	p := reNftPort.FindStringSubmatch(line)
	d := reNftDnat.FindStringSubmatch(line)
	if p == nil || d == nil {
		return Rule{}, false
	}
	from, _ := strconv.Atoi(p[1])
	to := from
	if p[2] != "" {
		to, _ = strconv.Atoi(p[2])
	}
	tp, _ := strconv.Atoi(d[2])
	protocol := "tcp"
	if strings.Contains(line, "udp dport") {
		protocol = "udp"
	}
	return Rule{Source: "nft", Protocol: protocol, From: from, To: to, TargetHost: d[1], TargetPort: tp, Line: line}, true
}

func parseSocat(line string) (Rule, bool) {
	in := reSocatIn.FindStringSubmatch(line)
	if in == nil {
		return Rule{}, false
	}
	rest := line[strings.Index(line, in[0])+len(in[0]):]
	to := reSocatTo.FindStringSubmatch(rest)
	if to == nil {
		return Rule{}, false
	}
	port, _ := strconv.Atoi(in[1])
	tp, _ := strconv.Atoi(to[2])
	protocol := "tcp"
	if strings.Contains(strings.ToUpper(in[0]), "UDP") {
		protocol = "udp"
	}
	return Rule{Source: "socat", Protocol: protocol, From: port, To: port, TargetHost: to[1], TargetPort: tp, Line: line}, true
}

var (
	reGostListen = regexp.MustCompile(`(?i)(?:^|\s)-L(?:=|\s+)(\S+)`)
	realmListen  = regexp.MustCompile(`(?i)^\s*listen\s*=\s*["']?([^"'\s#]+)`)
	realmRemote  = regexp.MustCompile(`(?i)^\s*remote\s*=\s*["']?([^"'\s#]+)`)
	realmFlag    = regexp.MustCompile(`(?i)(?:^|\s)-(l|r)(?:=|\s+)(\S+)`)
)

func parseProcess(line string) (Rule, bool) {
	lower := strings.ToLower(line)
	if strings.Contains(lower, "socat") {
		return parseSocat(line)
	}
	if strings.Contains(lower, "gost") {
		listen := reGostListen.FindStringSubmatch(line)
		if listen == nil {
			return Rule{}, false
		}
		return parseGost(listen[1], line)
	}
	if strings.Contains(lower, "realm") {
		flags := realmFlag.FindAllStringSubmatch(line, -1)
		listen, remote := "", ""
		for _, flag := range flags {
			if strings.EqualFold(flag[1], "l") {
				listen = flag[2]
			} else {
				remote = flag[2]
			}
		}
		if listen != "" && remote != "" {
			return makeDiscoveredRule("realm", listen, remote, line)
		}
	}
	return Rule{}, false
}

func parseGost(value, line string) (Rule, bool) {
	protocol := "tcp"
	if index := strings.Index(value, "://"); index >= 0 {
		protocol = strings.ToLower(value[:index])
		value = value[index+3:]
	}
	parts := strings.SplitN(value, "/", 2)
	if len(parts) != 2 {
		return Rule{}, false
	}
	listen, target := parts[0], parts[1]
	if i := strings.IndexAny(target, "?#"); i >= 0 {
		target = target[:i]
	}
	if protocol == "" {
		protocol = "tcp"
	}
	if listen == "" || target == "" {
		return Rule{}, false
	}
	return makeDiscoveredRule("gost", listen, target, line, protocol)
}

func parseRealm(lines []string) []Rule {
	var result []Rule
	listen := ""
	for _, line := range lines {
		if match := realmListen.FindStringSubmatch(line); match != nil {
			listen = strings.Trim(match[1], "\"'")
		}
		if match := realmRemote.FindStringSubmatch(line); match != nil && listen != "" {
			if rule, ok := makeDiscoveredRule("realm", listen, strings.Trim(match[1], "\"'"), line); ok {
				result = append(result, rule)
			}
			listen = ""
		}
	}
	return result
}

func parseHAProxy(lines []string) []Rule {
	var result []Rule
	section, sectionName := "", ""
	bindings := []string{}
	backendForFrontend := ""
	backendTargets := map[string]string{}
	frontends := []struct {
		binds   []string
		backend string
	}{}
	flush := func() {
		if section == "frontend" {
			frontends = append(frontends, struct {
				binds   []string
				backend string
			}{append([]string(nil), bindings...), backendForFrontend})
		}
	}
	for _, raw := range lines {
		fields := strings.Fields(strings.TrimSpace(raw))
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if fields[0] == "frontend" || fields[0] == "backend" {
			flush()
			section, sectionName = fields[0], ""
			if len(fields) > 1 {
				sectionName = fields[1]
			}
			bindings, backendForFrontend = nil, ""
			continue
		}
		if section == "frontend" && fields[0] == "bind" && len(fields) > 1 {
			bindings = append(bindings, fields[1])
		}
		if section == "frontend" && (fields[0] == "default_backend" || fields[0] == "use_backend") && len(fields) > 1 && backendForFrontend == "" {
			backendForFrontend = fields[1]
		}
		if section == "backend" && fields[0] == "server" && len(fields) > 2 && backendTargets[sectionName] == "" {
			backendTargets[sectionName] = fields[2]
		}
	}
	flush()
	for _, frontend := range frontends {
		target := backendTargets[frontend.backend]
		for _, bind := range frontend.binds {
			if rule, ok := makeDiscoveredRule("haproxy", bind, target, bind+" -> "+target); ok {
				result = append(result, rule)
			}
		}
	}
	return result
}

func parseNginx(lines []string) []Rule {
	var result []Rule
	var listens []string
	proxy := ""
	depth := 0
	inServer := false
	flush := func() {
		if proxy != "" {
			for _, listen := range listens {
				if rule, ok := makeDiscoveredRule("nginx", listen, proxy, listen+" -> "+proxy); ok {
					result = append(result, rule)
				}
			}
		}
		listens, proxy, inServer, depth = nil, "", false, 0
	}
	for _, raw := range lines {
		line := strings.TrimSpace(strings.SplitN(raw, "#", 2)[0])
		if strings.HasPrefix(line, "server") && strings.Contains(line, "{") {
			if inServer {
				flush()
			}
			inServer, depth = true, 1
			continue
		}
		if !inServer {
			continue
		}
		if strings.HasPrefix(line, "listen ") {
			fields := strings.Fields(strings.TrimSuffix(strings.TrimPrefix(line, "listen "), ";"))
			if len(fields) > 0 {
				listens = append(listens, fields[0])
			}
		}
		if strings.HasPrefix(line, "proxy_pass ") {
			proxy = strings.TrimSuffix(strings.TrimPrefix(line, "proxy_pass "), ";")
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth <= 0 {
			flush()
		}
	}
	if inServer {
		flush()
	}
	return result
}

func makeDiscoveredRule(source, listen, target, line string, protocols ...string) (Rule, bool) {
	listenHost, listenPort, err := parseEndpoint(listen)
	if err != nil || listenPort < 1 || listenPort > 65535 {
		return Rule{}, false
	}
	targetHost, targetPort, err := parseEndpoint(target)
	if err != nil || targetPort < 1 || targetPort > 65535 {
		return Rule{}, false
	}
	protocol := "tcp"
	if len(protocols) > 0 && strings.HasPrefix(strings.ToLower(protocols[0]), "udp") {
		protocol = "udp"
	}
	if strings.HasSuffix(strings.ToLower(listen), "/udp") {
		protocol = "udp"
	}
	_ = listenHost
	return Rule{Source: source, Protocol: protocol, From: listenPort, To: listenPort, TargetHost: targetHost, TargetPort: targetPort, Line: line}, true
}

func parseEndpoint(value string) (string, int, error) {
	value = strings.TrimSpace(strings.Trim(value, "\"'"))
	if _, err := strconv.Atoi(value); err == nil {
		value = ":" + value
	}
	if strings.HasPrefix(value, ":") {
		value = "0.0.0.0" + value
	}
	if strings.Contains(value, "://") {
		parsed, err := url.Parse(value)
		if err != nil {
			return "", 0, err
		}
		value = parsed.Host
	}
	host, portText, err := net.SplitHostPort(value)
	if err != nil {
		return "", 0, err
	}
	port, err := strconv.Atoi(portText)
	return strings.Trim(host, "[]"), port, err
}

// Landing 是链路发现的终点：落地节点的地址（可能有多个：节点地址、机器 IP）和端口（对外端口、监听端口）。
type Landing struct {
	Addrs []string
	Ports []int
}

// Hop 是追到的一跳。
type DiscoveredHop struct {
	Machine    string `json:"machine"`
	ListenPort int    `json:"listen_port"`
	TargetHost string `json:"target_host"`
	TargetPort int    `json:"target_port"`
	Rule       Rule   `json:"rule"`
}

// Trace 是一次链路发现的结果。Complete 为 true 表示追到了落地节点；否则 Problem 说明卡在哪里。
type Trace struct {
	Hops     []DiscoveredHop `json:"hops"`
	Complete bool            `json:"complete"`
	Problem  string          `json:"problem,omitempty"`
	// Reserved 是沿途机器上整段 DNAT 占用的端口段，分配新端口时要避开。
	Reserved map[string][]PortRange `json:"reserved"`
}

// HostResolver 把域名解析成 IP，用于匹配机器地址。
type HostResolver interface {
	LookupHost(ctx context.Context, host string) ([]string, error)
}

// TraceRoute 从 start（入口地址:端口）出发，按 snapshots 逐跳追踪。machineAddrs 是 LinkNest 已知的机器地址
// （对外地址、tolato IP），与快照里的本机地址合并后用于判断下一跳是哪台机器。
func TraceRoute(ctx context.Context, r HostResolver, startHost string, startPort int, snapshots []Snapshot,
	machineAddrs map[string][]string, landing Landing) Trace {
	t := Trace{Reserved: map[string][]PortRange{}}
	owner := map[string]string{}
	for m, addrs := range machineAddrs {
		for _, a := range addrs {
			owner[a] = m
		}
	}
	byMachine := map[string]Snapshot{}
	for _, s := range snapshots {
		byMachine[s.Machine] = s
		owner[s.Machine] = s.Machine
		for _, a := range s.Addrs {
			owner[a] = s.Machine
		}
		for _, rule := range s.Rules {
			if rule.To > rule.From {
				t.Reserved[s.Machine] = append(t.Reserved[s.Machine], PortRange{From: rule.From, To: rule.To})
			}
		}
	}
	isLanding := func(host string, port int) bool {
		hostIPs := resolveAll(ctx, r, host)
		for _, a := range landing.Addrs {
			for _, la := range resolveAll(ctx, r, a) {
				for _, h := range hostIPs {
					if la == h {
						for _, p := range landing.Ports {
							if p == port {
								return true
							}
						}
					}
				}
			}
		}
		return false
	}
	whose := func(host string) string {
		if m, ok := owner[host]; ok {
			return m
		}
		for _, ip := range resolveAll(ctx, r, host) {
			if m, ok := owner[ip]; ok {
				return m
			}
		}
		return ""
	}
	host, port := startHost, startPort
	seen := map[string]bool{}
	for i := 0; i < 8; i++ {
		if isLanding(host, port) {
			t.Complete = true
			return t
		}
		m := whose(host)
		if m == "" {
			t.Problem = fmt.Sprintf("%s:%d 不是任何已采集的机器，也不是落地节点", host, port)
			return t
		}
		key := fmt.Sprintf("%s:%d", m, port)
		if seen[key] {
			t.Problem = fmt.Sprintf("机器 %s 端口 %d 出现循环", m, port)
			return t
		}
		seen[key] = true
		snap, ok := byMachine[m]
		if !ok {
			t.Problem = fmt.Sprintf("机器 %s 没有采集快照", m)
			return t
		}
		var hit *Rule
		for j := range snap.Rules {
			if snap.Rules[j].match(port) {
				// 单端口规则优先于整段 DNAT
				if hit == nil || (hit.To > hit.From && snap.Rules[j].To == snap.Rules[j].From) {
					hit = &snap.Rules[j]
				}
			}
		}
		if hit == nil {
			t.Problem = fmt.Sprintf("机器 %s 上没有找到端口 %d 的转发规则", m, port)
			return t
		}
		next := hit.target(port)
		t.Hops = append(t.Hops, DiscoveredHop{Machine: m, ListenPort: port, TargetHost: hit.TargetHost, TargetPort: next, Rule: *hit})
		host, port = hit.TargetHost, next
	}
	t.Problem = "超过 8 跳仍未到达落地节点"
	return t
}

func resolveAll(ctx context.Context, r HostResolver, host string) []string {
	if ip := net.ParseIP(host); ip != nil {
		return []string{ip.String()}
	}
	if r == nil {
		return []string{host}
	}
	addrs, err := r.LookupHost(ctx, host)
	if err != nil {
		return []string{host}
	}
	return append(addrs, host)
}
