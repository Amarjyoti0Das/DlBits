package tui

import "testing"

func TestClampViewport(t *testing.T) {
	c, o := clampViewport(10, 0, 5, 3)
	if c != 4 || o != 2 {
		t.Fatalf("got (%d, %d), want (4, 2)", c, o)
	}
	c, o = clampViewport(1, 3, 5, 2)
	if c != 1 || o != 1 {
		t.Fatalf("got (%d, %d), want (1, 1)", c, o)
	}
	c, o = clampViewport(2, 1, 0, 3)
	if c != 0 || o != 0 {
		t.Fatalf("empty viewport got (%d, %d), want (0, 0)", c, o)
	}
}

func TestMoveViewportCursor(t *testing.T) {
	c, o := moveViewportCursor(0, 0, 10, 4, 5)
	if c != 5 || o != 2 {
		t.Fatalf("got (%d, %d), want (5, 2)", c, o)
	}
	c, o = moveViewportCursor(1, 0, 10, 4, -5)
	if c != 0 || o != 0 {
		t.Fatalf("got (%d, %d), want (0, 0)", c, o)
	}
}
