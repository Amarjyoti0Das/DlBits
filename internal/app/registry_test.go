package app

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestMoveSliceItem(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		from int
		to   int
		want []string
	}{
		{name: "move first down", in: []string{"a", "b", "c"}, from: 0, to: 2, want: []string{"b", "c", "a"}},
		{name: "move last up", in: []string{"a", "b", "c"}, from: 2, to: 0, want: []string{"c", "a", "b"}},
		{name: "move middle", in: []string{"a", "b", "c", "d"}, from: 1, to: 3, want: []string{"a", "c", "d", "b"}},
		{name: "same index", in: []string{"a", "b"}, from: 1, to: 1, want: []string{"a", "b"}},
		{name: "out of bounds", in: []string{"a", "b"}, from: -1, to: 5, want: []string{"a", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := slices.Clone(tc.in)
			got := moveSliceItem(in, tc.from, tc.to)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMoveOrderRelative(t *testing.T) {
	cases := []struct {
		name   string
		order  []string
		id     string
		target string
		before bool
		want   []string
	}{
		{name: "insert before", order: []string{"a", "b", "c"}, id: "c", target: "a", before: true, want: []string{"c", "a", "b"}},
		{name: "insert after", order: []string{"a", "b", "c"}, id: "a", target: "c", before: false, want: []string{"b", "c", "a"}},
		{name: "move down before", order: []string{"a", "b", "c", "d"}, id: "a", target: "c", before: true, want: []string{"b", "a", "c", "d"}},
		{name: "move up after", order: []string{"a", "b", "c", "d"}, id: "d", target: "b", before: false, want: []string{"a", "b", "d", "c"}},
		{name: "unknown id", order: []string{"a", "b"}, id: "z", target: "a", before: true, want: []string{"a", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newJobRegistry()
			r.order = append([]string(nil), tc.order...)
			r.MoveOrderRelative(tc.id, tc.target, tc.before)
			if !reflect.DeepEqual(r.OrderedIDs(), tc.want) {
				t.Fatalf("got %q, want %q", r.OrderedIDs(), tc.want)
			}
		})
	}
}

func TestHasStatusAndCloneDownload(t *testing.T) {
	if hasStatus(nil, core.StatusActive) {
		t.Fatal("nil download should not match status")
	}
	pct := 55.0
	job := &core.Download{
		Status:        core.StatusQueued,
		Files:         []string{"a"},
		FollowedBy:    []string{"gid2"},
		MergeProgress: &pct,
	}
	if !hasStatus(job, core.StatusActive, core.StatusQueued) {
		t.Fatal("expected queued download to match")
	}
	if hasStatus(job, core.StatusCompleted, core.StatusFailed) {
		t.Fatal("did not expect queued download to match terminal statuses")
	}
	cp := core.CloneDownload(*job)
	cp.Files[0] = "b"
	cp.FollowedBy[0] = "gid3"
	*cp.MergeProgress = 99
	if job.Files[0] != "a" || job.FollowedBy[0] != "gid2" || *job.MergeProgress != 55 {
		t.Fatalf("clone mutated source download: %+v", job)
	}
}
