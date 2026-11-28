package main

import (
	"log"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"goshell/locales"
)

// The settings dialog gathers the app's appearance, the terminals' look,
// the sidebars and the notifications in one place, as Kero's does: a page
// list on the left, and the page itself beside it. Every change applies at
// once and is saved.

// openSettings shows the settings dialog on a page, or on the page last
// shown when page is empty.
func (w *Window) openSettings(page string) {
	if page != "" {
		w.settingsPage = page
	}
	if w.settingsPage == "" {
		w.settingsPage = "appearance"
	}
	w.settingsOpen = true
}

// settingsDialog draws the settings: its pages, and the one chosen.
func (w *Window) settingsDialog(c *ui.Context) {
	if !w.settingsOpen {
		return
	}
	lk := lookFor(c)
	title, hint := w.settingsPageInfo()
	ui.Modal(c, &w.settingsOpen, func() {
		ui.Row(c).Width(760).Height(560).Radius(14).Clip().Background(lk.card).Children(func() {
			ui.Column(c).Width(180).FillHeight().Padding(14, 10).Gap(2).
				Background(lk.chip).BorderWidth(0, 1, 0, 0).BorderColor(lk.divider).Children(func() {
				ui.Text(c, locales.SettingsTitle()).FontSize(15).FontWeight(650).TextColor(lk.text).
					Padding(4, 8, 12, 8).SingleLine()
				w.settingsNavButton(c, lk, "general", iconGear, locales.SettingsGeneral())
				w.settingsNavButton(c, lk, "appearance", iconPalette, locales.MenuAppearance())
				w.settingsNavButton(c, lk, "terminal", iconTerminal, locales.SettingsTerminal())
				w.settingsNavButton(c, lk, "sidebar", iconPanel, locales.SettingsSidebar())
				w.settingsNavButton(c, lk, "notifications", iconBell, locales.SettingsNotifications())
				ui.Spacer(c)
				version := mygo.App.Version()
				if version == "" {
					version = "dev"
				}
				ui.Text(c, APP_NAME+" "+version).FontSize(10.5).TextColor(lk.textFaint).
					Padding(4, 8).SingleLine()
			})
			ui.Column(c).FillHeight().Grow(1).Padding(22, 18, 22, 16).Children(func() {
				ui.Text(c, title).FontSize(17).FontWeight(650).TextColor(lk.text).SingleLine()
				ui.Text(c, hint).FontSize(12).TextColor(lk.textMuted).LineHeight(1.35)
				ui.Scroll(c).Fill().Grow(1).Margin(0, 10, 0, 10).Children(func() {
					ui.Column(c).FillWidth().Gap(14).Children(func() {
						switch w.settingsPage {
						case "general":
							w.settingsGeneralPage(c, lk)
						case "terminal":
							w.settingsTerminalPage(c, lk)
						case "sidebar":
							w.settingsSidebarPage(c, lk)
						case "notifications":
							w.settingsNotificationsPage(c, lk)
						default:
							w.settingsAppearancePage(c, lk)
						}
					})
				})
				ui.Row(c).Gap(8).Children(func() {
					ui.Spacer(c)
					if ui.PrimaryButton(c, locales.BtnOK()).Clicked() {
						w.settingsOpen = false
					}
				})
			})
		})
	})
}

// settingsPageInfo is the title and the one-line hint of the page shown.
func (w *Window) settingsPageInfo() (string, string) {
	switch w.settingsPage {
	case "general":
		return locales.SettingsGeneral(), locales.SettingsGeneralHint()
	case "terminal":
		return locales.SettingsTerminal(), locales.SettingsTerminalHint()
	case "sidebar":
		return locales.SettingsSidebar(), locales.SettingsSidebarHint()
	case "notifications":
		return locales.SettingsNotifications(), locales.SettingsNotificationsHint()
	}
	return locales.MenuAppearance(), locales.SettingsAppearanceHint()
}

// settingsNavButton is one page of the settings dialog.
func (w *Window) settingsNavButton(c *ui.Context, lk *look, id string, icon *ui.SVG, label string) {
	selected := w.settingsPage == id
	b := ui.ButtonBase(c).FillWidth().Height(32).Padding(0, 8).Radius(6).Gap(8).Label(label)
	switch {
	case selected:
		b.Background(lk.accentSoft)
	case b.Hovered():
		b.Background(lk.rowHover)
	}
	fg := lk.textMuted
	if selected {
		fg = lk.accent
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14).TextColor(fg)
		ui.Text(c, label).FontSize(12.5).TextColor(fg).Grow(1).SingleLine().Ellipsis("…")
	})
	if b.Clicked() {
		w.settingsPage = id
	}
}

// settingsSection is the heading of a group of settings.
func settingsSection(c *ui.Context, lk *look, title string) {
	if title == "" {
		return
	}
	ui.Text(c, title).FontSize(11).FontWeight(650).TextColor(lk.textFaint).
		Padding(2, 0, 0, 0).SingleLine()
}

// settingsRow is a setting on the left and its control on the right.
func settingsRow(c *ui.Context, lk *look, label, detail string, control func()) {
	ui.Row(c).FillWidth().MinHeight(34).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, label).FontSize(12.5).TextColor(lk.text).SingleLine()
			if detail != "" {
				ui.Text(c, detail).FontSize(11).TextColor(lk.textMuted).SingleLine().Ellipsis("…")
			}
		})
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(control)
	})
}

// settingsGeneralPage chooses where a new local session starts.
func (w *Window) settingsGeneralPage(c *ui.Context, lk *look) {
	settingsSection(c, lk, locales.SettingsGeneral())
	settingsRow(c, lk, locales.SettingsNewSessionDir(), locales.SettingsNewSessionDirHint(), func() {
		chosen := 0
		if w.newSessionDir == "current" {
			chosen = 1
		}
		if ui.Segmented(c, &chosen, locales.SettingsNewSessionHome(), locales.SettingsNewSessionCurrent()).
			Label(locales.SettingsNewSessionDir()).Changed() {
			if chosen == 1 {
				w.newSessionDir = "current"
			} else {
				w.newSessionDir = ""
			}
			w.save()
		}
	})

	ui.Box(c).FillWidth().Height(1).Background(lk.divider).Margin(2, 0, 2, 0)
	settingsSection(c, lk, locales.SettingsLinks())
	settingsRow(c, lk, locales.SettingsLinkTarget(), locales.SettingsLinkTargetHint(), func() {
		chosen := 0
		if w.linkTarget == "browser" {
			chosen = 1
		}
		if ui.Segmented(c, &chosen, locales.SettingsLinkWebview(), locales.SettingsLinkBrowser()).
			Label(locales.SettingsLinkTarget()).Changed() {
			if chosen == 1 {
				w.linkTarget = "browser"
			} else {
				w.linkTarget = ""
			}
			w.save()
		}
	})
}

// settingsAppearancePage chooses the window's appearance, its language and
// its color theme.
func (w *Window) settingsAppearancePage(c *ui.Context, lk *look) {
	settingsSection(c, lk, locales.MenuAppearance())
	settingsRow(c, lk, locales.MenuAppearance(), "", func() {
		chosen := 0
		switch w.appTheme {
		case "light":
			chosen = 1
		case "dark":
			chosen = 2
		}
		if ui.Segmented(c, &chosen, locales.MenuFollowSystem(), locales.MenuLight(), locales.MenuDark()).
			Label(locales.MenuAppearance()).Changed() {
			w.setAppearance([]string{"", "light", "dark"}[chosen])
		}
	})
	settingsRow(c, lk, locales.MenuLanguage(), "", func() {
		tags := append([]string{""}, mygo.App.Languages()...)
		labels := make([]string, 0, len(tags))
		for _, tag := range tags {
			if tag == "" {
				labels = append(labels, locales.MenuFollowSystem())
			} else {
				labels = append(labels, i18n.Autonym(tag))
			}
		}
		chosen := 0
		for i, tag := range tags {
			if tag == mygo.App.ChosenLocale() {
				chosen = i
			}
		}
		language := labels[chosen]
		if ui.Select(c, &language, labels).Label(locales.MenuLanguage()).Changed() {
			for i, label := range labels {
				if label == language {
					mygo.App.SetLocale(tags[i])
					break
				}
			}
		}
	})

	ui.Box(c).FillWidth().Height(1).Background(lk.divider).Margin(2, 0, 2, 0)
	settingsSection(c, lk, locales.ColorThemeTitle())
	ui.Text(c, locales.ColorThemeHint()).FontSize(11.5).TextColor(lk.textMuted)
	for _, th := range colorThemes {
		w.settingsColorThemeRow(c, lk, th.id)
	}
}

// settingsColorThemeRow is one chrome color theme, with a preview of the
// appearance the window shows.
func (w *Window) settingsColorThemeRow(c *ui.Context, lk *look, id string) {
	selected := w.colorTheme == id
	row := ui.Row(c).FillWidth().Height(54).Padding(0, 8).Gap(10).Radius(8).
		AlignItems(ui.Center).Cursor(ui.CursorPointer)
	switch {
	case selected:
		row.Background(lk.accentSoft)
	case row.Hovered():
		row.Background(lk.rowHover)
	}
	th := colorThemeByID(id)
	if th == nil {
		return
	}
	row.Children(func() {
		preview := th.light
		if c.Theme().Dark {
			preview = th.dark
		}
		w.colorThemePreview(c, preview)
		ui.Text(c, colorThemeLabel(id)).FontSize(13).FontWeight(550).TextColor(lk.text).
			Grow(1).SingleLine().Ellipsis("…")
		if selected {
			ui.Icon(c, iconCheck).Size(14, 14).TextColor(lk.accent)
		}
	})
	if row.Clicked() {
		w.colorTheme = applyColorTheme(id)
		w.save()
	}
}

// terminalFontChoices are the families the font field offers, beyond any
// the user types: the system's, and the coding fonts Kero offers too.
var terminalFontChoices = []string{
	"System", "JetBrains Mono", "JetBrains Mono Nerd Font", "SF Mono", "Menlo",
	"Monaco", "Fira Code", "Cascadia Code", "Iosevka", "Berkeley Mono",
	"IBM Plex Mono", "Source Code Pro", "Hack", "Maple Mono",
}

// settingsTerminalPage chooses the terminals' font and their colors in
// each appearance.
func (w *Window) settingsTerminalPage(c *ui.Context, lk *look) {
	w.terminalPreview(c, lk)
	settingsSection(c, lk, locales.SettingsFont())
	settingsRow(c, lk, locales.SettingsFontFamily(), locales.SettingsFontFamilyHint(), func() {
		family := w.termFontFamily
		field := ui.Combobox(c, &family, terminalFontChoices).Width(220).
			Placeholder(locales.SettingsFontSystem()).Label(locales.SettingsFontFamily())
		if field.Changed() {
			w.termFontFamily = family
			w.applyTerminalFont()
		}
	})
	settingsRow(c, lk, locales.SettingsFontSize(), locales.SettingsFontSizeHint(), func() {
		size := w.termFontSize
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			stepper := ui.Stepper(c, &size, 8, 32, 1).Label(locales.SettingsFontSize())
			ui.Textf(c, "%d pt", int(size)).FontSize(12).TextColor(lk.textMuted).
				FontFeatures("tnum").SingleLine()
			if stepper.Changed() {
				w.termFontSize = size
				w.applyTerminalFont()
			}
		})
	})
	settingsRow(c, lk, locales.SettingsFontWeight(), "", func() {
		weight := float64(w.termFontWeight)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			stepper := ui.Stepper(c, &weight, 100, 900, 100).Label(locales.SettingsFontWeight())
			ui.Textf(c, "%d", int(weight)).FontSize(12).TextColor(lk.textMuted).
				FontFeatures("tnum").SingleLine()
			if stepper.Changed() {
				w.termFontWeight = int(weight)
				w.applyTerminalFont()
			}
		})
	})
	settingsRow(c, lk, locales.SettingsLineHeight(), "", func() {
		height := w.termLineHeight
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			stepper := ui.Stepper(c, &height, 1, 2, 0.05).Label(locales.SettingsLineHeight())
			ui.Textf(c, "%.2f", height).FontSize(12).TextColor(lk.textMuted).
				FontFeatures("tnum").SingleLine()
			if stepper.Changed() {
				w.termLineHeight = height
				w.applyTerminalFont()
			}
		})
	})
	settingsRow(c, lk, locales.SettingsCopyOnSelect(), locales.SettingsCopyOnSelectHint(), func() {
		if ui.Switch(c, &w.copyOnSelect).Label(locales.SettingsCopyOnSelect()).Changed() {
			w.applyCopyOnSelect()
		}
	})

	ui.Box(c).FillWidth().Height(1).Background(lk.divider).Margin(2, 0, 2, 0)
	settingsSection(c, lk, locales.SettingsTerminalColors())
	settingsRow(c, lk, locales.SettingsLightTheme(), locales.SettingsTerminalThemeHint(), func() {
		w.terminalThemeButton(c, lk, w.termLightThemeName, 0)
	})
	settingsRow(c, lk, locales.SettingsDarkTheme(), locales.SettingsTerminalThemeHint(), func() {
		w.terminalThemeButton(c, lk, w.termDarkThemeName, 1)
	})
}

// terminalPreview shows the font and the colors the terminals take: a
// prompt, a line, and some of their programs' colors.
func (w *Window) terminalPreview(c *ui.Context, lk *look) {
	light, dark := w.terminalThemes()
	th := light
	if c.Theme().Dark {
		th = dark
	}
	family := w.termFontFamily
	if family == "System" {
		family = ""
	}
	size := float32(w.termFontSize)
	version := mygo.App.Version()
	if version == "" {
		version = "dev"
	}
	ui.Box(c).FillWidth().Height(92).Radius(10).Clip().Background(th.Background).
		Border(1, lk.divider).Padding(12, 14).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, "$ goshell --version").Font(family).FontSize(size).
				TextColor(th.Palette[2]).SingleLine()
			ui.Text(c, APP_NAME+" "+version).Font(family).FontSize(size).
				TextColor(th.Foreground).SingleLine()
			ui.Row(c).Gap(4).Margin(4, 0, 0, 0).Children(func() {
				for i := 1; i <= 6; i++ {
					ui.Box(c).Size(7, 7).Radius(3.5).Background(th.Palette[i])
				}
			})
		})
	})
}

// terminalThemeButton names the theme of an appearance, and opens the
// picker that changes it.
func (w *Window) terminalThemeButton(c *ui.Context, lk *look, name string, target int) {
	label := terminalThemeLabel(name)
	b := ui.ButtonBase(c).Height(28).Width(220).Padding(0, 8).Radius(6).Gap(8).
		Border(1, lk.divider).Label(label)
	if b.Hovered() {
		b.Background(lk.rowHover)
	}
	b.Children(func() {
		terminalThemeSwatch(c, w.terminalThemePreview(name, target == 1))
		ui.Text(c, label).FontSize(12).TextColor(lk.textMuted).Grow(1).
			SingleLine().Ellipsis("…")
		ui.Icon(c, iconChevronDown).Size(10, 10).TextColor(lk.textFaint)
	})
	if b.Clicked() {
		w.openThemePicker(target)
	}
}

// settingsSidebarPage chooses which sidebars show and what the file
// sidebar follows.
func (w *Window) settingsSidebarPage(c *ui.Context, lk *look) {
	settingsSection(c, lk, locales.SettingsSidebar())
	settingsRow(c, lk, locales.SettingsShowSidebar(), locales.SettingsShowSidebarHint(), func() {
		if ui.Switch(c, &w.showSidebar).Label(locales.SettingsShowSidebar()).Changed() {
			w.save()
		}
	})
	settingsRow(c, lk, locales.SettingsShowFiles(), locales.SettingsShowFilesHint(), func() {
		if ui.Switch(c, &w.showFiles).Label(locales.SettingsShowFiles()).Changed() {
			w.save()
		}
	})
	ui.Box(c).FillWidth().Height(1).Background(lk.divider).Margin(2, 0, 2, 0)
	settingsRow(c, lk, locales.SettingsFollowDir(), locales.SettingsFollowDirHint(), func() {
		if ui.Switch(c, &w.followDir).Label(locales.SettingsFollowDir()).Changed() {
			if w.followDir {
				for _, tab := range w.tabs {
					if tab.files != nil {
						tab.files.lastTermDir = ""
					}
				}
			}
			w.save()
		}
	})
}

// settingsNotificationsPage chooses what tells the user a session needs
// them.
func (w *Window) settingsNotificationsPage(c *ui.Context, lk *look) {
	settingsSection(c, lk, locales.SettingsNotifications())
	settingsRow(c, lk, locales.SettingsNotifyBlocked(), locales.SettingsNotifyBlockedHint(), func() {
		if ui.Switch(c, &w.notifyBlocked).Label(locales.SettingsNotifyBlocked()).Changed() {
			w.save()
		}
	})
	settingsRow(c, lk, locales.SettingsNotifyError(), "", func() {
		if ui.Switch(c, &w.notifyError).Label(locales.SettingsNotifyError()).Changed() {
			w.save()
		}
	})
	settingsRow(c, lk, locales.SettingsNotifyDone(), "", func() {
		if ui.Switch(c, &w.notifyDone).Label(locales.SettingsNotifyDone()).Changed() {
			w.save()
		}
	})
	settingsRow(c, lk, locales.SettingsNotifySound(), "", func() {
		if ui.Switch(c, &w.notifySound).Label(locales.SettingsNotifySound()).Changed() {
			w.save()
		}
	})
	ui.Box(c).FillWidth().Height(1).Background(lk.divider).Margin(2, 0, 2, 0)
	settingsRow(c, lk, locales.SettingsDockBadge(), locales.SettingsDockBadgeHint(), func() {
		if ui.Switch(c, &w.dockBadge).Label(locales.SettingsDockBadge()).Changed() {
			w.save()
			w.syncAttentionBadge()
		}
	})
	settingsRow(c, lk, locales.SettingsDockBounce(), "", func() {
		if ui.Switch(c, &w.dockBounce).Label(locales.SettingsDockBounce()).Changed() {
			w.save()
		}
	})
}

// terminalThemes are the colors of the terminals in the light and dark
// appearances: the themes the settings chose, else the app's own.
func (w *Window) terminalThemes() (*terminal.Theme, *terminal.Theme) {
	light, dark := termLight, termDark
	if w.termLightTheme != nil {
		light = w.termLightTheme
	}
	if w.termDarkTheme != nil {
		dark = w.termDarkTheme
	}
	return light, dark
}

// loadTerminalThemes parses the themes the settings name.
func (w *Window) loadTerminalThemes() {
	w.termLightTheme = loadTerminalTheme(w.termLightThemeName)
	w.termDarkTheme = loadTerminalTheme(w.termDarkThemeName)
}

// terminalThemeCache keeps the themes the settings and the picker read, so
// that a page of them parses each once.
var terminalThemeCache = struct {
	sync.Mutex
	themes map[string]*terminal.Theme
}{}

func loadTerminalTheme(name string) *terminal.Theme {
	if name == "" {
		return nil
	}
	terminalThemeCache.Lock()
	th, ok := terminalThemeCache.themes[name]
	terminalThemeCache.Unlock()
	if ok {
		return th
	}
	th, err := terminal.GhosttyTheme(name)
	if err != nil {
		log.Println("terminal theme:", err)
		return nil
	}
	terminalThemeCache.Lock()
	if terminalThemeCache.themes == nil {
		terminalThemeCache.themes = map[string]*terminal.Theme{}
	}
	terminalThemeCache.themes[name] = th
	terminalThemeCache.Unlock()
	return th
}

// terminalThemePreview is the colors a theme shows in an appearance: its
// own, or the app's when no theme is chosen.
func (w *Window) terminalThemePreview(name string, dark bool) *terminal.Theme {
	if name != "" {
		return loadTerminalTheme(name)
	}
	light, darkTheme := w.terminalThemes()
	if dark {
		return darkTheme
	}
	return light
}

// terminalThemeSwatch previews a terminal theme: its background, some of
// its programs' colors, and a line of its text.
func terminalThemeSwatch(c *ui.Context, th *terminal.Theme) {
	if th == nil {
		return
	}
	ui.Box(c).Size(52, 20).Radius(4).Clip().Background(th.Background).
		Border(1, th.Foreground.Alpha(0.16)).Children(func() {
		ui.Row(c).Absolute().Top(5).Left(5).Gap(2).Children(func() {
			for i := 1; i <= 4; i++ {
				ui.Box(c).Size(5, 5).Radius(2.5).Background(th.Palette[i])
			}
		})
		ui.Box(c).Absolute().Bottom(4).Left(5).Width(24).Height(2).Radius(1).
			Background(th.Foreground)
	})
}

// setTerminalTheme takes the theme of one appearance, and colors every
// open terminal with both.
func (w *Window) setTerminalTheme(target int, name string) {
	if target == 1 {
		w.termDarkThemeName = name
	} else {
		w.termLightThemeName = name
	}
	w.loadTerminalThemes()
	w.applyTerminalThemes()
}

// applyTerminalThemes recolors every open terminal with the themes the
// settings chose, and keeps new terminals to them.
func (w *Window) applyTerminalThemes() {
	light, dark := w.terminalThemes()
	for _, tab := range w.tabs {
		if tab.term != nil {
			tab.term.SetTheme(light, dark)
		}
	}
	w.save()
}

// terminalFont is the font the settings chose: the system's monospaced
// font when no family is named.
func (w *Window) terminalFont() terminal.Font {
	family := w.termFontFamily
	if family == "System" {
		family = ""
	}
	weight := w.termFontWeight
	if weight <= 0 {
		weight = 400
	}
	lineHeight := w.termLineHeight
	if lineHeight <= 0 {
		lineHeight = 1
	}
	return terminal.Font{
		Family:     family,
		Size:       float32(w.termFontSize),
		Weight:     weight,
		LineHeight: float32(lineHeight),
	}
}

// applyCopyOnSelect copies what the pointer selects in every open
// terminal, as the setting asks.
func (w *Window) applyCopyOnSelect() {
	mode := terminal.CopyOnSelectNone
	if w.copyOnSelect {
		mode = terminal.CopyOnSelectClipboard
	}
	for _, tab := range w.tabs {
		if tab.term != nil {
			tab.term.SetCopyOnSelect(mode)
		}
	}
	w.save()
}

// applyTerminalFont gives every open terminal the font the settings chose,
// and keeps new terminals to it.
func (w *Window) applyTerminalFont() {
	font := w.terminalFont()
	for _, tab := range w.tabs {
		if tab.term != nil {
			tab.term.SetFont(font)
		}
	}
	w.save()
}

// terminalThemeLabel names a terminal theme: the app's own colors when no
// theme is chosen.
func terminalThemeLabel(name string) string {
	if name == "" {
		return locales.ThemeDefault()
	}
	return name
}

// openThemePicker shows the themes of Ghostty for one appearance.
func (w *Window) openThemePicker(target int) {
	if w.themeNames == nil {
		w.themeNames = terminal.GhosttyThemes()
	}
	w.themeTarget = target
	w.themeQuery = ""
	w.themeOpen = true
}

func (w *Window) themeDialog(c *ui.Context) {
	if !w.themeOpen {
		return
	}
	lk := lookFor(c)
	title := locales.ThemeLightTitle()
	if w.themeTarget == 1 {
		title = locales.ThemeDarkTitle()
	}
	ui.Modal(c, &w.themeOpen, func() {
		ui.Column(c).Width(460).Height(520).Padding(20).Gap(14).Children(func() {
			dialogHeading(c, title)
			ui.SearchField(c, &w.themeQuery).Label(locales.ThemeSearch())

			ui.Scroll(c).Fill().Grow(1).Children(func() {
				ui.Column(c).FillWidth().Gap(1).Children(func() {
					shown := w.filteredThemeNames()
					if len(shown) == 0 {
						ui.Text(c, locales.ThemeNone()).FontSize(12.5).TextColor(lk.textMuted).Padding(8, 10)
					}
					// the default comes first, then Ghostty's themes that match
					if w.themeQuery == "" {
						w.themeRow(c, lk, "", locales.ThemeDefault())
					}
					for _, name := range shown {
						w.themeRow(c, lk, name, name)
					}
				})
			})

			ui.Row(c).Gap(8).Children(func() {
				ui.Spacer(c)
				if ui.Button(c, locales.BtnCancel()).Clicked() {
					w.themeOpen = false
				}
			})
		})
	})
}

// themeRow is one choice of the theme picker: a quiet row that marks the
// theme in use and takes a click.
func (w *Window) themeRow(c *ui.Context, lk *look, name, label string) {
	current := w.termLightThemeName
	if w.themeTarget == 1 {
		current = w.termDarkThemeName
	}
	b := ui.ButtonBase(c).FillWidth().Height(34).Padding(0, 8).Radius(6).Gap(8).Label(label)
	if b.Hovered() {
		b.Background(lk.rowHover)
	}
	b.Children(func() {
		terminalThemeSwatch(c, w.terminalThemePreview(name, c.Theme().Dark))
		ui.Text(c, label).FontSize(13).TextColor(lk.text).Grow(1).SingleLine().Ellipsis("…")
		if current == name {
			ui.Icon(c, iconCheck).Size(14, 14).TextColor(lk.accent)
		}
	})
	if b.Clicked() {
		w.setTerminalTheme(w.themeTarget, name)
		w.themeOpen = false
	}
}

// filteredThemeNames narrows the theme names to what the search field asks
// for; with no query it shows the first ones only, for the view to stay fast.
func (w *Window) filteredThemeNames() []string {
	q := strings.ToLower(strings.TrimSpace(w.themeQuery))
	var names []string
	for _, name := range w.themeNames {
		if q == "" && len(names) >= 60 {
			break
		}
		if q != "" && !strings.Contains(strings.ToLower(name), q) {
			continue
		}
		names = append(names, name)
	}
	return names
}
