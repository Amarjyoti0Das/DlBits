// Package layout provides a single-pass HitMap registry populated during layout
// rendering so mouse hit-testing never duplicates coordinate math.
package layout

// Rect represents a 0-indexed terminal bounding box [X, X+W) x [Y, Y+H).
type Rect struct {
	X int
	Y int
	W int
	H int
}

// Contains reports whether terminal cell (x, y) falls inside r.
func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// HitEntry associates a logical interactive target ID with a screen Rect.
type HitEntry struct {
	ID   string
	Rect Rect
}

// HitMap records interactive bounding boxes for the most recently rendered frame.
type HitMap struct {
	entries []HitEntry
}

// Reset clears recorded hit targets before rendering a new frame.
func (h *HitMap) Reset() {
	h.entries = h.entries[:0]
}

// Register records a clickable target rectangle.
func (h *HitMap) Register(id string, rect Rect) {
	if id == "" || rect.W <= 0 || rect.H <= 0 {
		return
	}
	h.entries = append(h.entries, HitEntry{ID: id, Rect: rect})
}

// HitTest returns the topmost registered ID containing (x, y).
func (h *HitMap) HitTest(x, y int) (string, bool) {
	for i := len(h.entries) - 1; i >= 0; i-- {
		if h.entries[i].Rect.Contains(x, y) {
			return h.entries[i].ID, true
		}
	}
	return "", false
}
