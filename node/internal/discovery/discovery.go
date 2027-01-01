package discovery

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(--?(?:token|password|passwd|secret|auth|api-key)(?:=|\s+))([^\s]+)`),
	regexp.MustCompile(`(?i)((?:token|password|passwd|secret|authorization|api[_-]?key)\s*[:=]\s*["']?)([^\s"',;]+)`),
	regexp.MustCompile(`(?i)(://[^:/\s@]+:)[^@\s]+(@)`),
}

const maxConfigBytes = 1 << 20

// Scan gathers read-only forwarding evidence. Failures of individual commands or files are ignored.
func Scan() string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	var out strings.Builder
	writeSection(&out, "addr", command(ctx, "ip", "-o", "addr", "show"))
	writeSection(&out, "iptables", command(ctx, "iptables-save", "-t", "nat"))
	writeSection(&out, "nft", command(ctx, "nft", "list", "ruleset"))
	processes := redact(command(ctx, "ps", "-eo", "args="))
	writeSection(&out, "processes", processes)
	for _, source := range configSources(processes) {
		writeSection(&out, source.name, source.data)
	}
	return out.String()
}

type configSource struct{ name, data string }

func configSources(processes string) []configSource {
	patterns := []struct{ name, pattern string }{
		{"realm", "/etc/realm/*.toml"},
		{"realm", "/etc/realm/config.toml"},
		{"haproxy", "/etc/haproxy/haproxy.cfg"},
		{"nginx", "/etc/nginx/nginx.conf"},
		{"nginx", "/etc/nginx/conf.d/*.conf"},
		{"nginx", "/etc/nginx/stream.d/*.conf"},
	}
	var result []configSource
	seen := map[string]bool{}
	for _, item := range patterns {
		paths, _ := filepath.Glob(item.pattern)
		for _, path := range paths {
			if seen[path] {
				continue
			}
			seen[path] = true
			b, err := os.ReadFile(path)
			if err != nil || len(b) > maxConfigBytes {
				continue
			}
			result = append(result, configSource{name: item.name, data: redact(string(b))})
		}
	}
	for _, line := range strings.Split(processes, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		name := strings.ToLower(filepath.Base(fields[0]))
		section := ""
		flag := ""
		switch name {
		case "realm":
			section, flag = "realm", "-c"
		case "haproxy":
			section, flag = "haproxy", "-f"
		case "nginx":
			section, flag = "nginx", "-c"
		default:
			continue
		}
		for index := 1; index < len(fields); index++ {
			path := ""
			if strings.HasPrefix(fields[index], flag+"=") {
				path = strings.TrimPrefix(fields[index], flag+"=")
			} else if fields[index] == flag && index+1 < len(fields) {
				path = fields[index+1]
			}
			if path == "" || !strings.Contains(filepath.Ext(path), ".") {
				continue
			}
			if seen[path] {
				continue
			}
			if source, ok := readConfig(section, path); ok {
				seen[path] = true
				result = append(result, source)
			}
		}
	}
	return result
}

func readConfig(section, path string) (configSource, bool) {
	extension := strings.ToLower(filepath.Ext(path))
	if extension != ".conf" && extension != ".cfg" && extension != ".toml" && extension != ".json" {
		return configSource{}, false
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) > maxConfigBytes {
		return configSource{}, false
	}
	return configSource{name: section, data: redact(string(b))}, true
}

func command(ctx context.Context, name string, args ...string) string {
	b, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return ""
	}
	return string(b)
}

func redact(value string) string {
	for _, pattern := range secretPatterns {
		value = pattern.ReplaceAllString(value, `${1}[REDACTED]`)
	}
	return value
}

func writeSection(out *strings.Builder, name, data string) {
	if strings.TrimSpace(data) == "" {
		return
	}
	out.WriteString("### ")
	out.WriteString(name)
	out.WriteByte('\n')
	out.WriteString(strings.TrimSpace(data))
	out.WriteByte('\n')
}
