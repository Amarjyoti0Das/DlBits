package core

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type BandwidthSchedule struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Enabled        bool   `json:"enabled"`
	Weekdays       []int  `json:"weekdays,omitempty"`
	StartMinute    int    `json:"start_minute"`
	EndMinute      int    `json:"end_minute"`
	MaxBytesPerSec int64  `json:"max_bytes_per_sec"`
}

func ValidateBandwidthSchedule(s BandwidthSchedule) error {
	if strings.TrimSpace(s.ID) == "" {
		return fmt.Errorf("schedule id is required")
	}
	if s.StartMinute < 0 || s.StartMinute >= 1440 {
		return fmt.Errorf("schedule %q: start_minute must be in [0, 1439]", s.ID)
	}
	if s.EndMinute < 0 || s.EndMinute > 1440 {
		return fmt.Errorf("schedule %q: end_minute must be in [0, 1440]", s.ID)
	}
	if s.MaxBytesPerSec < 0 {
		return fmt.Errorf("schedule %q: max_bytes_per_sec must be >= 0", s.ID)
	}
	for _, wd := range s.Weekdays {
		if wd < 0 || wd > 6 {
			return fmt.Errorf("schedule %q: invalid weekday %d", s.ID, wd)
		}
	}
	return nil
}

func ActiveSpeedLimit(schedules []BandwidthSchedule, now time.Time) int64 {
	wd := int(now.Weekday())
	minOfDay := now.Hour()*60 + now.Minute()
	var effective int64
	for _, s := range schedules {
		if !s.Enabled || s.MaxBytesPerSec <= 0 {
			continue
		}
		if len(s.Weekdays) > 0 && !slices.Contains(s.Weekdays, wd) {
			continue
		}
		if !minuteInWindow(minOfDay, s.StartMinute, s.EndMinute) {
			continue
		}
		if effective == 0 || s.MaxBytesPerSec < effective {
			effective = s.MaxBytesPerSec
		}
	}
	return effective
}

func minuteInWindow(cur, start, end int) bool {
	if start == end {
		return true
	}
	if start < end {
		return cur >= start && cur < end
	}
	return cur >= start || cur < end
}
