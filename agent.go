package main

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
)

// A coding agent in a session, as Kero names the programs its sidebar
// shows: the program that reported an app through the Program Status
// Protocol, else the one the terminal's title names, else a local session
// whose program is the agent's own command, as a resumed one.

// agentInfo is one agent the app knows by name, with its mark when Simple
// Icons has one.
type agentInfo struct {
	id      string
	name    string
	mark    string
	color   string
	icon    *ui.SVG
	aliases []string
}

var agents = []agentInfo{
	{id: "claude", name: "Claude Code", mark: "C", color: "#d97757", icon: agentIconClaude,
		aliases: []string{"claude code", "claude"}},
	{id: "codex", name: "Codex", mark: "X", color: "#10a37f", icon: agentIconOpenAI,
		aliases: []string{"openai codex", "codex"}},
	{id: "gemini", name: "Gemini", mark: "G", color: "#4285f4", icon: agentIconGemini,
		aliases: []string{"gemini cli", "gemini"}},
	{id: "opencode", name: "OpenCode", mark: "O", color: "#f97316", icon: agentIconOpenCode,
		aliases: []string{"opencode"}},
	{id: "copilot", name: "Copilot", mark: "P", color: "#8957e5", icon: agentIconCopilot,
		aliases: []string{"github copilot", "copilot"}},
	{id: "cursor", name: "Cursor", mark: "U", color: "#7c3aed", icon: agentIconCursor,
		aliases: []string{"cursor agent", "cursor"}},
	{id: "aider", name: "Aider", mark: "A", color: "#22c55e",
		aliases: []string{"aider"}},
	{id: "cline", name: "Cline", mark: "L", color: "#0ea5e9", icon: agentIconCline,
		aliases: []string{"cline"}},
	{id: "qwen", name: "Qwen", mark: "Q", color: "#6366f1", icon: agentIconQwen,
		aliases: []string{"qwen code", "qwen"}},
	{id: "kimi", name: "Kimi", mark: "K", color: "#8b5cf6", icon: agentIconKimi,
		aliases: []string{"kimi"}},
	{id: "amp", name: "Amp", mark: "M", color: "#ec4899", icon: agentIconAmp,
		aliases: []string{"amp"}},
	{id: "goose", name: "Goose", mark: "S", color: "#f59e0b",
		aliases: []string{"goose"}},
	{id: "droid", name: "Droid", mark: "D", color: "#14b8a6",
		aliases: []string{"droid"}},
	{id: "kiro", name: "Kiro", mark: "R", color: "#06b6d4",
		aliases: []string{"kiro"}},
}

// Agent is the coding agent a session runs, or nil when it is not one the
// app knows.
func (t *Tab) Agent() *agentInfo {
	if t == nil {
		return nil
	}
	if t.status != nil {
		if sum, ok := t.status.summary(); ok {
			if a := detectAgent(sum.app); a != nil {
				return a
			}
		}
	}
	if a := detectAgentTitle(t.title); a != nil {
		return a
	}
	if t.cfg == nil {
		// a local program that is its own command, as a resumed agent
		if a := exactAgent(t.name); a != nil {
			return a
		}
	}
	return nil
}

// exactAgent is an agent a whole name names, without other words.
func exactAgent(text string) *agentInfo {
	words := agentWords(text)
	words = strings.TrimSpace(words)
	for i := range agents {
		for _, alias := range agents[i].aliases {
			if words == alias {
				return &agents[i]
			}
		}
	}
	return nil
}

// detectAgent is the agent a name, as an app, names: a name with a word of
// its own, so that another word that holds it is not taken for one.
func detectAgent(text string) *agentInfo {
	if text == "" {
		return nil
	}
	words := " " + agentWords(text) + " "
	for i := range agents {
		for _, alias := range agents[i].aliases {
			if strings.Contains(words, " "+alias+" ") {
				return &agents[i]
			}
		}
	}
	return nil
}

// detectAgentTitle is the agent a terminal title names. Agents put their
// name first, after a spinner, as "✳ Claude Code", so a title that starts
// with the name is one: a path that happens to have the word later is not.
func detectAgentTitle(text string) *agentInfo {
	if text == "" {
		return nil
	}
	words := agentWords(text)
	for i := range agents {
		for _, alias := range agents[i].aliases {
			if words == alias || strings.HasPrefix(words, alias+" ") {
				return &agents[i]
			}
		}
	}
	return nil
}

// agentWords lowercases a text and leaves its letters and digits as words,
// so that "✳ Claude Code" is "claude code".
func agentWords(text string) string {
	var b strings.Builder
	space := true
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			space = false
			continue
		}
		if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

// agentColor is the color of an agent's mark.
func agentColor(a *agentInfo) ui.Color {
	return ui.Hex(a.color)
}

// agentMark is a session's agent, as its icon in the sidebar: its logo
// when Simple Icons has one, else its letter, in its own color.
func (w *Window) agentMark(c *ui.Context, lk *look, a *agentInfo, size float32) ui.Element {
	return ui.Box(c).Size(size, size).Radius(size * 0.28).Center().Background(lk.chip).
		Children(func() {
			if a.icon != nil {
				ui.Icon(c, a.icon).Size(size*0.72, size*0.72).TextColor(agentColor(a))
				return
			}
			ui.Text(c, a.mark).FontSize(size * 0.48).FontWeight(700).
				TextColor(agentColor(a)).SingleLine()
		})
}

// agentChip names the agent in the terminal's title bar.
func (w *Window) agentChip(c *ui.Context, lk *look, a *agentInfo) {
	ui.Row(c).Height(20).Padding(0, 6).Radius(5).Gap(5).Shrink(0).
		Background(lk.chip).AlignItems(ui.Center).Children(func() {
		if a.icon != nil {
			ui.Icon(c, a.icon).Size(11, 11).TextColor(agentColor(a))
		} else {
			ui.Text(c, a.mark).FontSize(9.5).FontWeight(700).
				TextColor(agentColor(a)).SingleLine()
		}
		ui.Text(c, a.name).FontSize(11).TextColor(lk.textMuted).SingleLine()
	})
}

// agentTitle names a session for a notification, with its agent when the
// session's name does not already say it.
func agentTitle(tab *Tab, name string) string {
	a := tab.Agent()
	if a == nil || strings.Contains(strings.ToLower(name), strings.ToLower(a.name)) {
		return name
	}
	return a.name + " · " + name
}
