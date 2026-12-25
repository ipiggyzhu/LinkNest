package commerce

import (
	"testing"
	"time"

	"github.com/ipiggyzhu/linknest/server/internal/store/db"
)

func TestResolveFulfillmentKindUsesCurrentSubscription(t *testing.T) {
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	target := int64(7)
	other := int64(8)
	third := int64(9)
	expires := now.Add(10 * 24 * time.Hour)
	expired := now.Add(-time.Hour)

	tests := []struct {
		name          string
		kind          string
		period        string
		user          db.User
		sourcePlanID  *int64
		sourcePresent bool
		wantKind      string
		wantApply     bool
	}{
		{name: "new order paid after same plan became active", kind: "new", period: "monthly", user: db.User{PlanID: &target, ExpiresAt: &expires}, wantKind: "renew", wantApply: true},
		{name: "new order with no current plan", kind: "new", period: "monthly", user: db.User{}, sourcePresent: true, wantKind: "new", wantApply: true},
		{name: "new order does not downgrade an unlimited subscription", kind: "new", period: "monthly", user: db.User{PlanID: &target}, wantApply: false},
		{name: "new one-time order for the current plan becomes renewal", kind: "new", period: PeriodOnetime, user: db.User{PlanID: &target}, wantKind: "renew", wantApply: true},
		{name: "new order does not replace a different current plan", kind: "new", period: "monthly", user: db.User{PlanID: &other, ExpiresAt: &expires}, wantApply: false},
		{name: "active renewal", kind: "renew", period: "monthly", user: db.User{PlanID: &target, ExpiresAt: &expires}, wantKind: "renew", wantApply: true},
		{name: "expired renewal", kind: "renew", period: "monthly", user: db.User{PlanID: &target, ExpiresAt: &expired}, wantKind: "renew", wantApply: true},
		{name: "renewal after user switched plans", kind: "renew", period: "monthly", user: db.User{PlanID: &other, ExpiresAt: &expires}, wantApply: false},
		{name: "valid traffic reset", kind: "reset_traffic", period: PeriodResetTraffic, user: db.User{PlanID: &target, ExpiresAt: &expires}, wantKind: "reset_traffic", wantApply: true},
		{name: "traffic reset after user switched plans", kind: "reset_traffic", period: PeriodResetTraffic, user: db.User{PlanID: &other, ExpiresAt: &expires}, wantApply: false},
		{name: "traffic reset after subscription expired", kind: "reset_traffic", period: PeriodResetTraffic, user: db.User{PlanID: &target, ExpiresAt: &expired}, wantApply: false},
		{name: "change order paid after target became current", kind: "change", period: "monthly", user: db.User{PlanID: &target, ExpiresAt: &expires}, sourcePlanID: &other, sourcePresent: true, wantKind: "renew", wantApply: true},
		{name: "change order applies while captured source remains current", kind: "change", period: "monthly", user: db.User{PlanID: &other, ExpiresAt: &expires}, sourcePlanID: &other, sourcePresent: true, wantKind: "change", wantApply: true},
		{name: "change order does not overwrite a different later plan", kind: "change", period: "monthly", user: db.User{PlanID: &third, ExpiresAt: &expires}, sourcePlanID: &other, sourcePresent: true, wantApply: false},
		{name: "legacy change without captured source requires review", kind: "change", period: "monthly", user: db.User{PlanID: &other, ExpiresAt: &expires}, wantApply: false},
		{name: "unknown kind requires review", kind: "invalid", period: "monthly", user: db.User{}, wantApply: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotKind, gotApply := resolveFulfillmentKind(tt.kind, tt.period, tt.user, target, tt.sourcePlanID, tt.sourcePresent, now)
			if gotKind != tt.wantKind || gotApply != tt.wantApply {
				t.Fatalf("resolveFulfillmentKind() = (%q, %t), want (%q, %t)", gotKind, gotApply, tt.wantKind, tt.wantApply)
			}
		})
	}
}
