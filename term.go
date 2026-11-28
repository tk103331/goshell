package main

import (
	"os"
	"sync/atomic"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"goshell/locales"
)

// tabSeq gives every tab an id of its own, which a notification keeps
// until the tab's next report replaces it.
var tabSeq atomic.Int64

// Tab is an open terminal tab.
type Tab struct {
	id     int    // the tab's own id, for the notifications about it
	name   string // the name the tab was given when it was created
	title  string // the title the program set, if any
	term   *terminal.Terminal
	cfg    Config
	closer func()          // closes the connection the terminal is fed with
	status *programStatus  // the program's OSC 7501 reports
	files  *fileBrowser    // the right sidebar's folder
	git    *gitView        // the right sidebar's Git view
	resume *resumeTerminal // what the terminal knows of the OSC 7577 reports
}

func (t *Tab) Name() string {
	if t.title != "" {
		return t.title
	}
	return t.name
}

// newTab makes a terminal for a new tab, which the caller adds to the
// window with addTermTab once its connection is set up.
func (w *Window) newTab(name string, cfg Config, closer func(), opts terminal.Options) (*Tab, *terminal.Terminal, error) {
	tab := &Tab{id: int(tabSeq.Add(1)), name: name, cfg: cfg, closer: closer}
	// The Program Resume Protocol: every terminal has a token of its own,
	// in the environment of the first process on its pseudo-terminal, so
	// that the programs running there can tell the terminal how to bring
	// them back. A remote session has no token: the token must not leave
	// the machine.
	token := ""
	if opts.Conn == nil {
		token = newResumeToken()
		opts.Env = append(opts.Env, resumeTokenEnv+"="+token)
	}
	// Typing in a terminal is seeing what it finished: drop done and
	// error records, as the protocol says.
	previousKey := opts.OnKey
	opts.OnKey = func(mods ui.Modifiers, key ui.Key) bool {
		if tab.status != nil {
			tab.status.markSeen()
		}
		if previousKey != nil {
			return previousKey(mods, key)
		}
		return false
	}
	opts.OnTitle = func(title string) {
		w.onMain(func() { tab.title = title })
	}
	opts.OnExit = func(int) {
		w.showToast(locales.ToastSessionEnded(name), "")
		w.removeTab(tab)
	}
	// a Command+click on a URL shows the page beside the terminal, and
	// one on a file path opens the file there
	opts.OpenLink = func(link string) bool { return w.openLink(tab, link) }
	opts.OnSearch = func(s terminal.SearchStatus) {
		w.onMain(func() {
			if w.selectedTab() != tab {
				return
			}
			w.findTotal, w.findSel, w.findSearching = s.Total, s.Selected, s.Searching
		})
	}
	// the terminal and its card read as one surface, in the appearance
	// the window shows, or in the themes the settings chose
	opts.Theme, opts.DarkTheme = w.terminalThemes()
	opts.Font = w.terminalFont()
	if w.copyOnSelect {
		opts.CopyOnSelect = terminal.CopyOnSelectClipboard
	}
	if opts.Padding == (terminal.Padding{}) {
		// the card's own room, inside its rounded edge
		opts.Padding = terminal.Padding{X: 14, Y: 10}
	}
	term, err := terminal.New(opts)
	tab.term = term
	if err == nil {
		tab.status = newProgramStatus(term, w.invalidate, func(rec programRecord) {
			w.noticeProgram(tab, rec)
		})
		attachProgramStatus(tab)
		attachResume(tab, token, w.resume)
		if cfg == nil {
			tab.useFiles(localFiles{})
		}
	}
	return tab, term, err
}

func (w *Window) addTermTab(tab *Tab) {
	w.tabs = append(w.tabs, tab)
	w.selected = len(w.tabs) - 1
	w.syncMenus()
}

func (w *Window) selectedTab() *Tab {
	if w.selected < 0 || w.selected >= len(w.tabs) {
		return nil
	}
	return w.tabs[w.selected]
}

// removeTab closes the tab's terminal and its connection, and takes the tab
// out of the window. The records of the programs that reported to the
// terminal stay: the terminal ended, and the protocol says a terminal keeps
// them when it ends for any reason but the user closing it.
func (w *Window) removeTab(tab *Tab) {
	w.removeTabRecords(tab, false)
}

// closeTab takes the tab out of the window, as the user closing it does:
// the records of the programs that reported to the terminal go, for the
// protocol says a terminal drops them when the user closes it on purpose.
func (w *Window) closeTab(tab *Tab) {
	w.removeTabRecords(tab, true)
}

// removeTabRecords takes the tab out of the window, and drops the records
// of the programs that reported to its terminal when discard is true.
func (w *Window) removeTabRecords(tab *Tab, discard bool) {
	w.closeStatusNotification(tab)
	detachProgramStatus(tab)
	detachResume(tab, discard)
	if tab.files != nil && tab.files.src != nil {
		tab.files.src.Close()
	}
	if tab.term != nil {
		tab.term.Close()
	}
	if tab.closer != nil {
		tab.closer()
	}
	w.onMain(func() {
		for i, t := range w.tabs {
			if t == tab {
				w.tabs = append(w.tabs[:i], w.tabs[i+1:]...)
				if i < w.selected {
					w.selected--
				}
				if w.selected >= len(w.tabs) {
					w.selected = len(w.tabs) - 1
				}
				break
			}
		}
		w.syncMenus()
	})
}

func (w *Window) closeAll() {
	tabs := append([]*Tab(nil), w.tabs...)
	for _, tab := range tabs {
		w.removeTab(tab)
	}
	// the records of the programs that can be brought back are written
	// down, as the app goes
	if w.resume != nil {
		w.resume.flush()
	}
	// the copies of remote files opened here go with the window
	if w.openTemp != "" {
		os.RemoveAll(w.openTemp)
		w.openTemp = ""
	}
	w.closePanes()
}
