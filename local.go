package main

import "github.com/egoist/mygo/plugins/terminal"

// openLocal opens a tab with the user's shell, in home, or in the folder
// of the local session shown when the settings ask for that.
func (w *Window) openLocal() {
	w.collapsedHosts["local"] = false
	dir := ""
	if w.newSessionDir == "current" {
		if tab := w.selectedTab(); tab != nil && tab.cfg == nil && tab.term != nil {
			dir = tab.term.Dir()
		}
	}
	tab, _, err := w.newTab("local", nil, nil, terminal.Options{Dir: dir})
	if err != nil {
		w.showError(err)
		return
	}
	w.onMain(func() {
		w.addTermTab(tab)
	})
}
