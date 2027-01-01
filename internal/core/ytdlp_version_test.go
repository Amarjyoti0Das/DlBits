package core

import "testing"

func TestIsYtDlpVersionNewer(t *testing.T) {
	cases := []struct {
		current string
		latest  string
		want    bool
	}{
		{"2025.12.01", "2026.01.15", true},
		{"2026.01.15", "2026.01.15", false},
		{"2026.01.15", "2025.12.01", false},
		{"2026.01.15", "2026.01.15.1", true},
		{"2026.01.15.1", "2026.01.15.2", true},
		{"2026.01.15.2", "2026.01.15.1", false},
		{"v2026.01.15", "2026.02.01", true},
		{"2026.01.15", "v2026.01.16", true},
		{"2026.01.15-nightly", "2026.01.16", true},
		{"unknown", "2026.01.16", false},
		{"2026.01.16", "latest", false},
		{"", "2026.01.16", false},
		{"2026.01.16", "", false},
	}
	for _, tc := range cases {
		got := IsYtDlpVersionNewer(tc.current, tc.latest)
		if got != tc.want {
			t.Errorf("IsYtDlpVersionNewer(%q, %q) = %v, want %v", tc.current, tc.latest, got, tc.want)
		}
	}
}
