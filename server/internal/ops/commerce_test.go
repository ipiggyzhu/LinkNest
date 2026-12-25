package ops

import (
	"encoding/json"
	"testing"
	"time"
)

func TestOptionalTimeUpdateDistinguishesOmittedNullAndValue(t *testing.T) {
	current := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	newValue := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	cases := []struct {
		name    string
		json    string
		want    *time.Time
		wantErr bool
	}{
		{name: "omitted keeps current", json: `{}`, want: &current},
		{name: "null clears", json: `{"starts_at":null}`},
		{name: "timestamp replaces", json: `{"starts_at":"2026-02-03T04:05:06Z"}`, want: &newValue},
		{name: "invalid timestamp is rejected", json: `{"starts_at":"not-a-time"}`, wantErr: true},
		{name: "invalid type is rejected", json: `{"starts_at":0}`, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var input struct {
				StartsAt optionalTime `json:"starts_at"`
			}
			if err := json.Unmarshal([]byte(tc.json), &input); err != nil {
				if tc.wantErr {
					return
				}
				t.Fatal(err)
			}
			if tc.wantErr {
				t.Fatal("expected invalid input error")
			}
			got := input.StartsAt.apply(&current)
			if tc.want == nil {
				if got != nil {
					t.Fatalf("got %v, want nil", got)
				}
				return
			}
			if got == nil || !got.Equal(*tc.want) {
				t.Fatalf("got %v, want %v", got, *tc.want)
			}
		})
	}
}
