package main

import (
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"goshell/locales"
)

// The sessions that need the user, as Kero gathers them: a session whose
// program is blocked, failed or done stands out in the sidebar, the app
// badge counts them, a notification says when one arrives while the user
// looks elsewhere, and one shortcut jumps to the next.

// attentionCount is how many sessions need the user now.
func (w *Window) attentionCount() int {
	n := 0
	for _, tab := range w.tabs {
		if tab == nil || tab.status == nil {
			continue
		}
		if sum, ok := tab.status.summary(); ok && statusNeedsAttention(sum.state) {
			n++
		}
	}
	return n
}

// syncAttentionBadge puts the count of sessions that need the user on the
// app's icon, when it changed.
func (w *Window) syncAttentionBadge() {
	if w.win == nil {
		return
	}
	n := w.attentionCount()
	if !w.dockBadge {
		n = 0
	}
	if n == w.attentionBadge {
		return
	}
	w.attentionBadge = n
	mygo.App.SetBadgeCount(n)
}

// nextAttentionIndex is the session after the selected one that needs the
// user most: a blocked one first, then one that failed or finished.
func (w *Window) nextAttentionIndex() int {
	if i := w.nextAttentionTab(func(rec programRecord) bool {
		return rec.state == statusBlocked
	}); i >= 0 {
		return i
	}
	return w.nextAttentionTab(func(rec programRecord) bool {
		return statusNeedsAttention(rec.state)
	})
}

// nextAttentionTab finds the next tab after the selected one whose summary
// want takes. It keeps the selected tab itself out, as jumping means going
// somewhere else.
func (w *Window) nextAttentionTab(want func(programRecord) bool) int {
	n := len(w.tabs)
	if n == 0 {
		return -1
	}
	start := w.selected
	if start < 0 || start >= n {
		start = n - 1
	}
	for k := 1; k <= n; k++ {
		i := (start + k) % n
		if i == w.selected {
			continue
		}
		tab := w.tabs[i]
		if tab == nil || tab.status == nil {
			continue
		}
		if sum, ok := tab.status.summary(); ok && want(sum) {
			return i
		}
	}
	return -1
}

// jumpToAttention shows the next session that needs the user, and says so
// when none does.
func (w *Window) jumpToAttention() {
	if i := w.nextAttentionIndex(); i >= 0 {
		tab := w.tabs[i]
		w.selected = i
		w.revealTab(tab)
		w.syncMenus()
		w.invalidate()
		return
	}
	w.showToast(locales.ToastNothingNeedsYou(), "")
}

// revealTab unfolds the host of a session, so that the session shows in
// the sidebar.
func (w *Window) revealTab(tab *Tab) {
	if tab == nil {
		return
	}
	key := "local"
	if tab.cfg != nil {
		key = hostKey(tab.cfg)
	}
	w.collapsedHosts[key] = false
}

// selectTab makes a tab the one the window shows, when it is still open.
func (w *Window) selectTab(tab *Tab) bool {
	for i, t := range w.tabs {
		if t != tab {
			continue
		}
		w.selected = i
		w.revealTab(tab)
		w.syncMenus()
		w.invalidate()
		return true
	}
	return false
}

// focusTab brings the window forward and shows a tab, as a click on its
// notification does.
func (w *Window) focusTab(tab *Tab) {
	w.onMain(func() {
		if !w.selectTab(tab) {
			return
		}
		if w.win == nil {
			return
		}
		if w.win.IsMinimized() {
			w.win.Restore()
		}
		w.win.Show()
		w.win.Focus()
	})
}

// watching says whether the user looks at the session: it is selected,
// and the app has the keyboard.
func (w *Window) watching(tab *Tab) bool {
	if tab == nil || w.win == nil || w.selectedTab() != tab {
		return false
	}
	return mygo.App.IsActive() && w.win.IsFocused()
}

// noticeProgram tells about a session that came to need the user, or
// finished, while the user was elsewhere: a notification, and a bounce of
// the app's icon for a program that waits or failed.
func (w *Window) noticeProgram(tab *Tab, rec programRecord) {
	if tab == nil || !statusNeedsAttention(rec.state) {
		return
	}
	mygo.RunOnMain(func() {
		if w.watching(tab) || !w.notifyState(rec.state) {
			return
		}
		w.showStatusNotification(tab, rec)
		if w.dockBounce && (rec.state == statusBlocked || rec.state == statusError) {
			mygo.App.Dock.Bounce(false)
		}
	})
}

// notifyState says whether the settings ask to be told about a state.
func (w *Window) notifyState(state string) bool {
	switch state {
	case statusBlocked:
		return w.notifyBlocked
	case statusError:
		return w.notifyError
	case statusDone:
		return w.notifyDone
	}
	return false
}

// showStatusNotification shows what a session needs, with a click that
// brings the session forward.
func (w *Window) showStatusNotification(tab *Tab, rec programRecord) {
	if !mygo.NotificationsSupported() {
		return
	}
	id := notificationID(tab)
	n := mygo.NewNotification(mygo.NotificationOptions{
		ID:       id,
		Group:    id,
		Title:    notificationTitle(tab, rec),
		Subtitle: notificationSubtitle(rec),
		Body:     notificationBody(rec),
		Silent:   !w.notifySound,
	})
	n.OnClick(func() {
		w.focusTab(tab)
		n.Close()
	})
	go func() { _ = n.Show() }()
}

// notificationID names the notification of a tab: a new one replaces the
// one before it.
func notificationID(tab *Tab) string {
	return "goshell/session/" + strconv.Itoa(tab.id)
}

// closeStatusNotification drops the notification of a tab that is gone.
func (w *Window) closeStatusNotification(tab *Tab) {
	if w.win == nil || tab == nil || !mygo.NotificationsSupported() {
		return
	}
	n := mygo.NewNotification(mygo.NotificationOptions{ID: notificationID(tab)})
	n.Close()
}

// notificationTitle says which session needs the user.
func notificationTitle(tab *Tab, rec programRecord) string {
	name := tab.Name()
	if tab.cfg != nil {
		name = tab.cfg.Name() + " · " + name
	}
	name = agentTitle(tab, name)
	switch rec.state {
	case statusBlocked:
		return locales.NotifyNeedsYouTitle(name)
	case statusError:
		return locales.NotifyFailedTitle(name)
	case statusDone:
		return locales.NotifyDoneTitle(name)
	}
	return name
}

// notificationSubtitle is the state, and the program that reported it.
func notificationSubtitle(rec programRecord) string {
	subtitle := statusLabel(rec.state)
	if name := statusName(rec); name != "" {
		subtitle += " · " + name
	}
	return subtitle
}

// notificationBody is what the program said, or a sentence that says what
// its state means.
func notificationBody(rec programRecord) string {
	if msg := sanitizeText(rec.msg); msg != "" {
		return msg
	}
	switch rec.state {
	case statusBlocked:
		switch rec.kind {
		case statusPermission:
			return locales.NotifyPermissionBody()
		case statusQuestion:
			return locales.NotifyQuestionBody()
		case statusAuth:
			return locales.NotifyAuthBody()
		}
		return locales.NotifyNeedsYouBody()
	case statusError:
		return locales.NotifyFailedBody()
	case statusDone:
		return locales.NotifyDoneBody()
	}
	return ""
}

// attentionButton is the sidebar's count of sessions that need the user,
// which jumps to the next one.
func (w *Window) attentionButton(c *ui.Context, lk *look, n int) {
	fg, bg := statusTint(lk, statusBlocked)
	b := ui.ButtonBase(c).Size(46, 26).Radius(6).Center().Gap(4).Background(bg).
		Label(locales.AttentionCount(n))
	b.Children(func() {
		ui.Icon(c, iconBell).Size(11, 11).TextColor(fg)
		ui.Textf(c, "%d", n).FontSize(11).FontWeight(650).TextColor(fg).FontFeatures("tnum")
	})
	b.Tooltip(locales.AttentionCount(n))
	if b.Clicked() {
		w.jumpToAttention()
	}
}
