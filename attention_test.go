package main

import "testing"

// statusIn makes a status that holds one report, for the tests below.
func statusIn(t *testing.T, state, msg string) *programStatus {
	t.Helper()
	st := newProgramStatus(nil, nil, nil)
	st.apply(programReport{id: "job", state: state, msg: msg})
	return st
}

func TestAttentionCount(t *testing.T) {
	w := &Window{collapsedHosts: map[string]bool{}}
	w.tabs = []*Tab{
		{id: 1, status: statusIn(t, statusWorking, "")},
		{id: 2, status: statusIn(t, statusDone, "Built")},
		{id: 3, status: statusIn(t, statusBlocked, "Approve?")},
		{id: 4}, // a terminal that has not reported
	}
	if n := w.attentionCount(); n != 2 {
		t.Fatalf("attentionCount = %d, want 2", n)
	}
}

func TestNextAttentionIndex(t *testing.T) {
	w := &Window{collapsedHosts: map[string]bool{}}
	w.tabs = []*Tab{
		{id: 1, status: statusIn(t, statusDone, "Built")},
		{id: 2, status: statusIn(t, statusBlocked, "Approve?")},
		{id: 3, status: statusIn(t, statusWorking, "")},
	}

	// From a finished session, the blocked one comes first.
	w.selected = 0
	if i := w.nextAttentionIndex(); i != 1 {
		t.Fatalf("next from 0 = %d, want 1", i)
	}

	// From the blocked one, the finished one is next.
	w.selected = 1
	if i := w.nextAttentionIndex(); i != 0 {
		t.Fatalf("next from 1 = %d, want 0", i)
	}

	// A session does not jump to itself, and work asks for nothing.
	w.tabs = []*Tab{{id: 1, status: statusIn(t, statusBlocked, "Approve?")}}
	w.selected = 0
	if i := w.nextAttentionIndex(); i != -1 {
		t.Fatalf("next from the only session = %d, want -1", i)
	}
	w.tabs = []*Tab{{id: 1, status: statusIn(t, statusWorking, "")}}
	if i := w.nextAttentionIndex(); i != -1 {
		t.Fatalf("next to work = %d, want -1", i)
	}
}

func TestRevealTabUnfoldsHost(t *testing.T) {
	w := &Window{collapsedHosts: map[string]bool{"local": true}}
	w.revealTab(&Tab{id: 1})
	if w.collapsedHosts["local"] {
		t.Fatal("the local host stayed folded")
	}
}
