package main

// Moving between sessions, as Kero's Next Session, Previous Session and
// Go to Session do: the tabs move in the order the sidebar lists them,
// and the host of the chosen one unfolds.

// selectOffset shows the session d places after the selected one,
// wrapping at either end.
func (w *Window) selectOffset(d int) {
	n := len(w.tabs)
	if n == 0 {
		return
	}
	i := w.selected
	if i < 0 || i >= n {
		i = 0
	}
	w.selectSessionAt((i + d%n + n) % n)
}

// selectSessionAt shows the session at index, when one is there.
func (w *Window) selectSessionAt(index int) {
	if index < 0 || index >= len(w.tabs) {
		return
	}
	w.selected = index
	w.revealTab(w.tabs[index])
	w.syncMenus()
	w.invalidate()
}
