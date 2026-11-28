package main

import (
	"testing"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"goshell/locales"
)

func TestBoolValue(t *testing.T) {
	if !boolValue(nil, true) || boolValue(nil, false) {
		t.Fatal("a missing setting did not take its default")
	}
	on, off := true, false
	if !boolValue(&on, false) || boolValue(&off, true) {
		t.Fatal("a setting in the file did not win")
	}
}

func TestTerminalThemesFollowTheSettings(t *testing.T) {
	w := newWindow()
	light, dark := w.terminalThemes()
	if light != termLight || dark != termDark {
		t.Fatal("the app's own colors are not the default")
	}

	w.termLightTheme = &terminal.Theme{Foreground: ui.Hex("#111111")}
	w.termDarkTheme = &terminal.Theme{Foreground: ui.Hex("#eeeeee")}
	light, dark = w.terminalThemes()
	if light != w.termLightTheme || dark != w.termDarkTheme {
		t.Fatal("the chosen themes are not used")
	}
}

func TestTerminalFont(t *testing.T) {
	w := newWindow()
	font := w.terminalFont()
	if font.Family != "" || font.Size != 13 || font.Weight != 400 || font.LineHeight != 1 {
		t.Fatalf("the default font = %+v", font)
	}
	w.termFontFamily = "Menlo"
	w.termFontSize = 16
	w.termFontWeight = 600
	w.termLineHeight = 1.25
	font = w.terminalFont()
	if font.Family != "Menlo" || font.Size != 16 || font.Weight != 600 || font.LineHeight != 1.25 {
		t.Fatalf("the chosen font = %+v", font)
	}
}

func TestTerminalThemeLabel(t *testing.T) {
	if got := terminalThemeLabel(""); got != locales.ThemeDefault() {
		t.Fatalf("no theme is named %q", got)
	}
	if got := terminalThemeLabel("Catppuccin Mocha"); got != "Catppuccin Mocha" {
		t.Fatalf("a theme is named %q", got)
	}
}

func TestLoadTerminalTheme(t *testing.T) {
	if th := loadTerminalTheme(""); th != nil {
		t.Fatal("no theme loaded one")
	}
	if th := loadTerminalTheme("a theme that is not there"); th != nil {
		t.Fatal("a missing theme loaded")
	}
	names := terminal.GhosttyThemes()
	if len(names) == 0 {
		t.Skip("this build has no Ghostty themes")
	}
	if th := loadTerminalTheme(names[0]); th == nil {
		t.Fatalf("%q did not load", names[0])
	}
}

func TestSettingsDialogDraws(t *testing.T) {
	// the appearance page asks the app for its language, which a tester
	// has not started; the other pages need nothing of it
	for _, page := range []string{"general", "terminal", "sidebar", "notifications"} {
		w := newWindow()
		w.appTheme = "light"
		w.settingsOpen = true
		w.settingsPage = page
		tester := ui.NewTester(w.view, 1024, 720)
		tester.Frame()
		if _, ok := tester.Find(locales.SettingsTitle()); !ok {
			t.Fatalf("%s: the settings dialog did not draw its title", page)
		}
		if _, ok := tester.Find(locales.SettingsNotifications()); !ok {
			t.Fatalf("%s: the settings dialog did not draw its pages", page)
		}
	}
}
