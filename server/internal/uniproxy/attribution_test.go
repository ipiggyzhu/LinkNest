package uniproxy

import "testing"

func TestUserIsAssigned(t *testing.T) {
	users := map[int64]struct{}{42: {}}
	for _, tt := range []struct {
		name  string
		users map[int64]struct{}
		id    int64
		want  bool
	}{
		{"member", users, 42, true},
		{"unknown user", users, 43, false},
		{"empty membership", map[int64]struct{}{}, 42, false},
		{"nil membership", nil, 42, false},
		{"zero user", users, 0, false},
		{"negative user", users, -1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := userIsAssigned(tt.users, tt.id); got != tt.want {
				t.Fatalf("userIsAssigned(%v, %d) = %t, want %t", tt.users, tt.id, got, tt.want)
			}
		})
	}
}
