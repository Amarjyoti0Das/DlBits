package core

import (
	"testing"
	"time"
)

func TestEvaluateRoutingRules(t *testing.T) {
	rules := []RoutingRule{
		{
			ID:         "r-low",
			Name:       "Videos folder",
			Enabled:    true,
			Priority:   20,
			SourceKind: SourceMediaURL,
			Category:   "media",
			Dir:        "/dl/media",
			Tags:       []string{"video"},
			SpeedLimit: 500_000,
		},
		{
			ID:          "r-high",
			Name:        "ISOs",
			Enabled:     true,
			Priority:    10,
			HostPattern: "*.ubuntu.com",
			Extensions:  []string{"iso"},
			Category:    "isos",
			Dir:         "/dl/iso",
			Tags:        []string{"linux", "iso"},
		},
		{
			ID:          "r-disabled",
			Name:        "Disabled",
			Enabled:     false,
			Priority:    1,
			HostPattern: "releases.ubuntu.com",
			Category:    "wrong",
		},
	}

	got := EvaluateRoutingRules(rules, "https://releases.ubuntu.com/24.04/ubuntu.iso", SourceHTTP)
	if got.Category != "isos" || got.Dir != "/dl/iso" || len(got.Tags) != 2 {
		t.Fatalf("unexpected iso routing decision: %+v", got)
	}

	gotMedia := EvaluateRoutingRules(rules, "https://example.com/watch?v=1", SourceMediaURL)
	if gotMedia.Category != "media" || gotMedia.SpeedLimit != 500_000 {
		t.Fatalf("unexpected media routing decision: %+v", gotMedia)
	}
}

func TestActiveSpeedLimit(t *testing.T) {
	schedules := []BandwidthSchedule{
		{
			ID:             "work",
			Name:           "Work hours",
			Enabled:        true,
			Weekdays:       []int{int(time.Monday), int(time.Tuesday)},
			StartMinute:    9 * 60,
			EndMinute:      17 * 60,
			MaxBytesPerSec: 1_000_000,
		},
		{
			ID:             "overnight",
			Name:           "Night cap",
			Enabled:        true,
			StartMinute:    23 * 60,
			EndMinute:      6 * 60,
			MaxBytesPerSec: 2_000_000,
		},
	}

	mon10 := time.Date(2026, 12, 28, 10, 0, 0, 0, time.Local)
	if got := ActiveSpeedLimit(schedules, mon10); got != 1_000_000 {
		t.Fatalf("mon10 got %d, want 1000000", got)
	}
	sun2330 := time.Date(2026, 12, 27, 23, 30, 0, 0, time.Local)
	if got := ActiveSpeedLimit(schedules, sun2330); got != 2_000_000 {
		t.Fatalf("sun2330 got %d, want 2000000", got)
	}
	sun12 := time.Date(2026, 12, 27, 12, 0, 0, 0, time.Local)
	if got := ActiveSpeedLimit(schedules, sun12); got != 0 {
		t.Fatalf("sun12 got %d, want 0", got)
	}
}

func TestValidateHookConfig(t *testing.T) {
	if err := ValidateHookConfig(HookConfig{
		ID:      "h1",
		Name:    "notify",
		Event:   HookOnCompleted,
		Command: "echo done",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ValidateHookConfig(HookConfig{
		ID:    "h2",
		Event: HookOnCompleted,
	}); err == nil {
		t.Fatal("expected error for missing command and webhook_url")
	}
}
