package ops

import (
	"reflect"
	"testing"
)

func TestNormalizeMachineRoles(t *testing.T) {
	tests := []struct {
		name    string
		input   []string
		want    []string
		wantErr bool
	}{
		{name: "no roles", input: []string{}, want: []string{}},
		{name: "front role", input: []string{"front"}, want: []string{"front"}},
		{name: "landing role", input: []string{"landing"}, want: []string{"landing"}},
		{name: "both roles have stable order", input: []string{"landing", "front"}, want: []string{"front", "landing"}},
		{name: "duplicate role is collapsed", input: []string{"front", "front"}, want: []string{"front"}},
		{name: "whitespace and case are normalized", input: []string{" LANDING ", "Front"}, want: []string{"front", "landing"}},
		{name: "unknown role is rejected", input: []string{"middle"}, wantErr: true},
		{name: "unicode role is rejected", input: []string{"前置"}, wantErr: true},
		{name: "empty role value is rejected", input: []string{""}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeMachineRoles(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalizeMachineRoles(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("normalizeMachineRoles(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
		})
	}
}

func TestMachineLinkCodeIsStableAndValid(t *testing.T) {
	tests := []struct {
		name    string
		front   string
		landing string
	}{
		{name: "ordinary hosts", front: "front-la", landing: "home-01"},
		{name: "long hosts", front: "front-very-long-host-name.example", landing: "landing-very-long-host-name.example"},
		{name: "long alphanumeric hosts", front: "frontabcdefghijklmnopqrstuvwxyz0123456789", landing: "landingabcdefghijklmnopqrstuvwxyz0123456789"},
		{name: "unicode hosts", front: "香港入口", landing: "家宽落地"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := machineLinkCode(tt.front, tt.landing)
			if got == "" || len(got) > 64 || !codePattern.MatchString(got) {
				t.Fatalf("machineLinkCode(%q, %q) = %q, want valid route code", tt.front, tt.landing, got)
			}
			if again := machineLinkCode(tt.front, tt.landing); again != got {
				t.Fatalf("machineLinkCode is not stable: %q then %q", got, again)
			}
			if other := machineLinkCode(tt.front, tt.landing+"-other"); other == got {
				t.Fatalf("different landing host produced duplicate route code %q", got)
			}
		})
	}
}
