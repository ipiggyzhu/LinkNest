package discovery

import (
	"strings"
	"testing"
)

func TestRedactSecrets(t *testing.T) {
	got := redact("socat --password=hunter2 token=abc Authorization: Bearer")
	if strings.Contains(got, "hunter2") || strings.Contains(got, "token=abc") {
		t.Fatalf("secret not redacted: %s", got)
	}
}

func TestWriteSectionOmitsEmptyAndPreservesRaw(t *testing.T) {
	var out strings.Builder
	writeSection(&out, "nft", " ")
	writeSection(&out, "iptables", "-A PREROUTING --dport 443\n")
	if got := out.String(); got != "### iptables\n-A PREROUTING --dport 443\n" {
		t.Fatalf("section output: %q", got)
	}
}
