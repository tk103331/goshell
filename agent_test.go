package main

import "testing"

func TestDetectAgent(t *testing.T) {
	cases := map[string]string{
		"claude":               "claude",
		"org.anthropic.claude": "claude",
		"openai codex":         "codex",
		"gemini cli":           "gemini",
		"opencode":             "opencode",
		"github copilot":       "copilot",
		"notes":                "",
		"my-deploy-tool":       "",
		"aiderish":             "",
	}
	for text, want := range cases {
		got := detectAgent(text)
		id := ""
		if got != nil {
			id = got.id
		}
		if id != want {
			t.Errorf("detectAgent(%q) = %q, want %q", text, id, want)
		}
	}
}

func TestDetectAgentTitle(t *testing.T) {
	cases := map[string]string{
		"✳ Claude Code":           "claude",
		"claude":                  "claude",
		"OpenAI Codex":            "codex",
		"Gemini CLI":              "gemini",
		"opencode · myproject":    "opencode",
		"GitHub Copilot":          "copilot",
		"aider — main.py":         "aider",
		"~/src/notes":             "",
		"user@host: ~/code":       "",
		"vim claude.md":           "",
		"myproject · Claude Code": "",
	}
	for title, want := range cases {
		got := detectAgentTitle(title)
		id := ""
		if got != nil {
			id = got.id
		}
		if id != want {
			t.Errorf("detectAgentTitle(%q) = %q, want %q", title, id, want)
		}
	}
}

func TestTabAgent(t *testing.T) {
	st := newProgramStatus(nil, nil, nil)
	st.apply(programReport{state: statusWorking, app: "codex"})
	tab := &Tab{status: st}
	if a := tab.Agent(); a == nil || a.id != "codex" {
		t.Fatalf("the reported app gave %+v", a)
	}

	tab = &Tab{title: "✳ Claude Code"}
	if a := tab.Agent(); a == nil || a.id != "claude" {
		t.Fatalf("the title gave %+v", a)
	}

	// a resumed agent names the tab with its command
	tab = &Tab{name: "aider"}
	if a := tab.Agent(); a == nil || a.id != "aider" {
		t.Fatalf("the command gave %+v", a)
	}

	// a remote host named after an agent is not the agent
	tab = &Tab{name: "claude", cfg: &SSHConfig{data: &SSHConfigData{}}}
	if a := tab.Agent(); a != nil {
		t.Fatalf("a host name gave %+v", a)
	}
}

func TestAgentTitle(t *testing.T) {
	tab := &Tab{title: "Codex"}
	if got := agentTitle(tab, "local"); got != "Codex · local" {
		t.Fatalf("agentTitle = %q", got)
	}
	if got := agentTitle(tab, "Codex"); got != "Codex" {
		t.Fatalf("agentTitle repeated the agent: %q", got)
	}
}
