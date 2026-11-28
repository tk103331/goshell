package main

import "testing"

func TestSelectOffset(t *testing.T) {
	w := &Window{
		collapsedHosts: map[string]bool{},
		tabs:           []*Tab{{id: 1}, {id: 2}, {id: 3}},
		selected:       0,
	}
	w.selectOffset(1)
	if w.selected != 1 {
		t.Fatalf("next = %d, want 1", w.selected)
	}
	w.selectOffset(1)
	if w.selected != 2 {
		t.Fatalf("next again = %d, want 2", w.selected)
	}
	w.selectOffset(1)
	if w.selected != 0 {
		t.Fatalf("next wrapped to %d, want 0", w.selected)
	}
	w.selectOffset(-1)
	if w.selected != 2 {
		t.Fatalf("previous wrapped to %d, want 2", w.selected)
	}
}

func TestSelectSessionAt(t *testing.T) {
	w := &Window{
		collapsedHosts: map[string]bool{"local": true},
		tabs:           []*Tab{{id: 1}, {id: 2}},
		selected:       0,
	}
	w.selectSessionAt(1)
	if w.selected != 1 {
		t.Fatalf("selected = %d, want 1", w.selected)
	}
	if w.collapsedHosts["local"] {
		t.Fatal("the host stayed folded")
	}
	w.selectSessionAt(9)
	if w.selected != 1 {
		t.Fatalf("an absent session moved the selection to %d", w.selected)
	}
}
