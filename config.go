package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"goshell/locales"
)

// Config is a host the sidebar keeps: an SSH server, a Docker daemon or a
// Kubernetes cluster. Opening one starts a terminal session in a tab; Docker
// and Kubernetes ask which container first.
type Config interface {
	Name() string
	Type() string
	Data() interface{}
	// Fields builds the fields of a config dialog, binding them to the
	// config's own data, which editing writes through at once. The window
	// serves dialogs the fields open, as a file picker.
	Fields(c *ui.Context, editing bool, w *Window)
	// Validate says what the dialog's fields still miss, "" when they are
	// enough to connect.
	Validate() string
	// Apply moves what the fields hold that is not a string, as the port
	// of SSH, and sets the type.
	Apply()
	// Prefill sets what the fields hold that is not a string from the
	// data, before a modify dialog shows.
	Prefill()
	Term(w *Window)
}

// openCreate opens the dialog that creates a config.
func (w *Window) openCreate() {
	w.pendingSSH = &SSHConfig{data: &SSHConfigData{Port: 22}, port: "22"}
	w.pendingDock = &DockerConfig{data: &DockerConfigData{}}
	kubeconfig := defaultKubeconfig()
	w.pendingK8S = &K8SConfig{data: &K8SConfigData{
		Source:     "kubeconfig",
		Kubeconfig: kubeconfig,
	}, kube: kubeconfig != ""}
	if kubeconfig == "" {
		w.pendingK8S.data.Source = "token"
	}
	w.confEditing = nil
	w.confKind = "SSH"
	w.confTitle = locales.CreateConfig()
	w.confOpen = true
}

// openModify opens the dialog that edits a config.
func (w *Window) openModify(conf Config) {
	conf.Prefill()
	w.confEditing = conf
	w.confTitle = locales.ModifyConfig(conf.Name())
	w.confOpen = true
}

func (w *Window) removeConfig(index int) {
	if index < 0 || index >= len(w.confs) {
		return
	}
	w.confs = append(w.confs[:index], w.confs[index+1:]...)
	w.save()
}

func (w *Window) configDialog(c *ui.Context) {
	lk := lookFor(c)
	ui.Modal(c, &w.confOpen, func() {
		ui.Column(c).Width(560).Padding(20).Gap(14).Children(func() {
			dialogHeading(c, w.confTitle)

			var err string
			if w.confEditing != nil {
				w.hostKindBadge(c, lk, w.confEditing.Type())
				w.confEditing.Fields(c, true, w)
				err = w.confEditing.Validate()
			} else {
				ui.Text(c, locales.HostKindHint()).FontSize(12).TextColor(lk.textMuted)
				w.hostKindCards(c, lk)
				ui.Box(c).FillWidth().Height(1).Background(lk.divider).Margin(0, 2, 0, 2)
				switch w.confKind {
				case "SSH":
					w.pendingSSH.Fields(c, false, w)
					err = w.pendingSSH.Validate()
				case "Docker":
					w.pendingDock.Fields(c, false, w)
					err = w.pendingDock.Validate()
				case "K8S":
					w.pendingK8S.Fields(c, false, w)
					err = w.pendingK8S.Validate()
				}
			}

			if err != "" {
				ui.Text(c, err).FontSize(12.5).TextColor(lk.danger)
			}

			ui.Row(c).Gap(8).Children(func() {
				ui.Spacer(c)
				if ui.Button(c, locales.BtnCancel()).Clicked() {
					w.confOpen = false
				}
				ok := ui.PrimaryButton(c, locales.BtnOK())
				if err != "" {
					ok.Disabled(true)
				}
				if ok.Clicked() {
					w.confOk()
				}
			})
		})
	})
}

// hostKindCards are the three ways to add a host, as cards.
func (w *Window) hostKindCards(c *ui.Context, lk *look) {
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		for _, kind := range []string{"SSH", "Docker", "K8S"} {
			kind := kind
			selected := w.confKind == kind
			card := ui.Column(c).Grow(1).Basis(0).Height(78).Padding(10, 10).Gap(4).
				Radius(10).Border(1, lk.cardBorder).Cursor(ui.CursorPointer)
			switch {
			case selected:
				card.Background(lk.accentSoft)
				card.Border(1, lk.accent)
			case card.Hovered():
				card.Background(lk.rowHover)
			}
			card.Children(func() {
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					fg, bg := typeTint(kindType(kind), lk)
					ui.Box(c).Size(22, 22).Radius(6).Center().Background(bg).Children(func() {
						ui.Icon(c, typeIcon(kindType(kind))).Size(12, 12).TextColor(fg)
					})
					ui.Text(c, kindLabel(kindType(kind))).FontSize(12.5).FontWeight(600).
						TextColor(lk.text).Grow(1).SingleLine()
					if selected {
						ui.Icon(c, iconCheck).Size(12, 12).TextColor(lk.accent)
					}
				})
				ui.Text(c, kindDescription(kind)).FontSize(10.5).TextColor(lk.textMuted).LineHeight(1.3)
			})
			if card.Clicked() {
				w.confKind = kind
			}
		}
	})
}

// hostKindBadge is the type of a host being edited.
func (w *Window) hostKindBadge(c *ui.Context, lk *look, kind string) {
	fg, bg := typeTint(kindType(kind), lk)
	ui.Row(c).FillWidth().Height(38).Padding(0, 10).Gap(8).Radius(8).
		Background(lk.chip).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(22, 22).Radius(6).Center().Background(bg).Children(func() {
			ui.Icon(c, typeIcon(kindType(kind))).Size(12, 12).TextColor(fg)
		})
		ui.Text(c, kindLabel(kindType(kind))).FontSize(12.5).FontWeight(600).TextColor(lk.text)
	})
}

func kindType(kind string) string {
	return strings.ToLower(kind)
}

func kindDescription(kind string) string {
	switch kind {
	case "SSH":
		return locales.HostKindSSH()
	case "Docker":
		return locales.HostKindDocker()
	case "K8S":
		return locales.HostKindK8S()
	}
	return ""
}

func (w *Window) confOk() {
	var cfg Config
	if w.confEditing != nil {
		cfg = w.confEditing
	} else {
		switch w.confKind {
		case "SSH":
			cfg = w.pendingSSH
		case "Docker":
			cfg = w.pendingDock
		case "K8S":
			cfg = w.pendingK8S
		default:
			return
		}
	}
	cfg.Apply()
	if w.confEditing == nil {
		w.confs = append(w.confs, cfg)
	}
	w.confOpen = false
	w.save()
}

// appFile is what load and save keep in the app's JSON file.
type appFile struct {
	Sessions []json.RawMessage `json:"sessions"`
	Commands []*Cmd            `json:"commands"`

	Appearance string `json:"appearance,omitempty"`
	ColorTheme string `json:"colorTheme,omitempty"`

	// TerminalTheme is the theme one version kept for both appearances;
	// it is read, and written while the two match, so that an older app
	// still finds it.
	TerminalTheme      string  `json:"terminalTheme,omitempty"`
	TerminalLightTheme string  `json:"terminalLightTheme,omitempty"`
	TerminalDarkTheme  string  `json:"terminalDarkTheme,omitempty"`
	TerminalFontSize   float64 `json:"terminalFontSize,omitempty"`
	TerminalFontFamily string  `json:"terminalFontFamily,omitempty"`
	TerminalFontWeight int     `json:"terminalFontWeight,omitempty"`
	TerminalLineHeight float64 `json:"terminalLineHeight,omitempty"`
	CopyOnSelect       *bool   `json:"copyOnSelect,omitempty"`
	NewSessionDir      string  `json:"newSessionDir,omitempty"`
	LinkTarget         string  `json:"linkTarget,omitempty"`

	SidebarHidden bool    `json:"sidebarHidden,omitempty"`
	SidebarWidth  float32 `json:"sidebarWidth,omitempty"`
	FilesHidden   bool    `json:"filesHidden,omitempty"`
	FilesWidth    float32 `json:"filesWidth,omitempty"`
	RightView     int     `json:"rightView,omitempty"`
	FollowDir     *bool   `json:"followDir,omitempty"`

	NotifyBlocked *bool `json:"notifyBlocked,omitempty"`
	NotifyError   *bool `json:"notifyError,omitempty"`
	NotifyDone    *bool `json:"notifyDone,omitempty"`
	NotifySound   *bool `json:"notifySound,omitempty"`
	DockBadge     *bool `json:"dockBadge,omitempty"`
	DockBounce    *bool `json:"dockBounce,omitempty"`

	DockerDefault bool `json:"dockerDefault,omitempty"`
}

// boolValue reads a setting that is on unless the file says otherwise.
func boolValue(v *bool, def bool) bool {
	if v == nil {
		return def
	}
	return *v
}

// boolPtr writes a setting, including one that is off.
func boolPtr(v bool) *bool { return &v }

func (w *Window) load() error {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}
	w.path = filepath.Join(dir, "goshell.json")

	// the records of the programs that can be brought back, which the last
	// run left in the app's data directory
	w.resume = openResumeStore(filepath.Join(dir, "resume.json"))
	w.resume.changed = w.invalidate

	data, err := os.ReadFile(w.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var f appFile
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	for _, raw := range f.Sessions {
		var probe map[string]interface{}
		if err := json.Unmarshal(raw, &probe); err != nil {
			continue
		}
		t, _ := probe["type"].(string)
		switch t {
		case "ssh":
			cfg := &SSHConfig{data: &SSHConfigData{}}
			if json.Unmarshal(raw, cfg.data) == nil {
				w.confs = append(w.confs, cfg)
			}
		case "docker":
			cfg := &DockerConfig{data: &DockerConfigData{}}
			if json.Unmarshal(raw, cfg.data) == nil {
				w.confs = append(w.confs, cfg)
			}
		case "k8s":
			cfg := &K8SConfig{data: &K8SConfigData{}}
			if json.Unmarshal(raw, cfg.data) == nil {
				w.confs = append(w.confs, cfg)
			}
		}
	}
	w.cmds = f.Commands
	w.appTheme = f.Appearance
	w.colorTheme = f.ColorTheme
	if w.colorTheme == "" {
		w.colorTheme = "paper"
	}
	w.colorTheme = applyColorTheme(w.colorTheme)
	w.termLightThemeName = f.TerminalLightTheme
	w.termDarkThemeName = f.TerminalDarkTheme
	if w.termLightThemeName == "" && w.termDarkThemeName == "" && f.TerminalTheme != "" {
		// one theme, from a version that knew one for both appearances
		w.termLightThemeName, w.termDarkThemeName = f.TerminalTheme, f.TerminalTheme
	}
	w.loadTerminalThemes()
	w.termFontSize = f.TerminalFontSize
	if w.termFontSize <= 0 {
		w.termFontSize = 13
	}
	w.termFontFamily = f.TerminalFontFamily
	if w.termFontFamily == "" {
		w.termFontFamily = "System"
	}
	w.termFontWeight = f.TerminalFontWeight
	if w.termFontWeight <= 0 {
		w.termFontWeight = 400
	}
	w.termLineHeight = f.TerminalLineHeight
	if w.termLineHeight <= 0 {
		w.termLineHeight = 1
	}
	w.copyOnSelect = boolValue(f.CopyOnSelect, false)
	w.newSessionDir = f.NewSessionDir
	w.linkTarget = f.LinkTarget
	w.notifyBlocked = boolValue(f.NotifyBlocked, true)
	w.notifyError = boolValue(f.NotifyError, true)
	w.notifyDone = boolValue(f.NotifyDone, true)
	w.notifySound = boolValue(f.NotifySound, true)
	w.dockBadge = boolValue(f.DockBadge, true)
	w.dockBounce = boolValue(f.DockBounce, true)
	w.showSidebar = !f.SidebarHidden
	if f.SidebarWidth > 0 {
		w.sidebar = min(max(f.SidebarWidth, 200), 520)
	}
	w.rightView = f.RightView
	if w.rightView != rightGit {
		w.rightView = rightFiles
	}
	w.showFiles = !f.FilesHidden
	if f.FilesWidth > 0 {
		w.filesWidth = min(max(f.FilesWidth, 200), 560)
	}
	if f.FollowDir != nil {
		w.followDir = *f.FollowDir
	}
	w.dockerDefaultAdded = f.DockerDefault
	return nil
}

func (w *Window) save() {
	if w.path == "" {
		return
	}
	followDir := w.followDir
	f := appFile{
		Commands:           w.cmds,
		Appearance:         w.appTheme,
		ColorTheme:         w.colorTheme,
		TerminalLightTheme: w.termLightThemeName,
		TerminalDarkTheme:  w.termDarkThemeName,
		TerminalFontSize:   w.termFontSize,
		TerminalFontFamily: w.termFontFamily,
		TerminalFontWeight: w.termFontWeight,
		TerminalLineHeight: w.termLineHeight,
		CopyOnSelect:       boolPtr(w.copyOnSelect),
		NewSessionDir:      w.newSessionDir,
		LinkTarget:         w.linkTarget,
		SidebarHidden:      !w.showSidebar,
		SidebarWidth:       w.sidebar,
		FilesHidden:        !w.showFiles,
		FilesWidth:         w.filesWidth,
		RightView:          w.rightView,
		FollowDir:          &followDir,
		NotifyBlocked:      boolPtr(w.notifyBlocked),
		NotifyError:        boolPtr(w.notifyError),
		NotifyDone:         boolPtr(w.notifyDone),
		NotifySound:        boolPtr(w.notifySound),
		DockBadge:          boolPtr(w.dockBadge),
		DockBounce:         boolPtr(w.dockBounce),
		DockerDefault:      w.dockerDefaultAdded,
	}
	if w.termLightThemeName != "" && w.termLightThemeName == w.termDarkThemeName {
		// an older app knows one theme for both appearances
		f.TerminalTheme = w.termLightThemeName
	}
	for _, conf := range w.confs {
		data, err := json.Marshal(conf.Data())
		if err != nil {
			log.Println(err)
			continue
		}
		f.Sessions = append(f.Sessions, json.RawMessage(data))
	}
	data, err := json.Marshal(f)
	if err != nil {
		log.Println(err)
		return
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err == nil {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Println(err)
			return
		}
	}
	if err := os.WriteFile(w.path, data, 0o600); err != nil {
		log.Println(err)
	}
}
