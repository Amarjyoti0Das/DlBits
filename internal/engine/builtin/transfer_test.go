package builtin

import (
	"context"
	"testing"
)

func TestParseContentRangeStart(t *testing.T) {
	cases := []struct {
		header string
		start  int64
		total  int64
		ok     bool
	}{
		{"bytes 100-199/500", 100, 500, true},
		{"bytes 0-9/*", 0, 0, true},
		{"bytes */500", 0, 0, false},
		{"items 0-9/10", 0, 0, false},
		{"bytes 10-5/100", 0, 0, false},
		{"bytes 0-10/10", 0, 0, false},
		{"", 0, 0, false},
	}
	for _, tc := range cases {
		start, total, ok := parseContentRangeStart(tc.header)
		if ok != tc.ok || (ok && (start != tc.start || total != tc.total)) {
			t.Errorf("parseContentRangeStart(%q) = (%d, %d, %v), want (%d, %d, %v)", tc.header, start, total, ok, tc.start, tc.total, tc.ok)
		}
	}
}

func TestAddURIRejectsEmptyHost(t *testing.T) {
	c := NewClient()
	defer c.Shutdown()
	if _, err := c.AddURI(context.Background(), "http:///foo", nil); err == nil {
		t.Fatal("expected error for URL without host")
	}
}
