package ops

import (
	"testing"

	"github.com/ipiggyzhu/linknest/server/internal/store/db"
)

func TestMachineLinkExistingEntryMustBelongToExactRoute(t *testing.T) {
	otherRouteID := int64(41)
	currentRouteID := int64(42)
	entries := []db.NodeEntry{
		{RouteID: &otherRouteID},
		{}, // 直连入口不代表已经连上前置机
	}

	if nodeHasRouteEntry(entries, currentRouteID) {
		t.Fatal("entry on another route was treated as an existing machine link")
	}
	entries = append(entries, db.NodeEntry{RouteID: &currentRouteID})
	if !nodeHasRouteEntry(entries, currentRouteID) {
		t.Fatal("entry on the exact route was not recognized")
	}
	if nodeHasRouteEntry(entries, 0) {
		t.Fatal("missing route ID was treated as an existing machine link")
	}
}
