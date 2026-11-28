package main

import (
	"embed"

	"github.com/egoist/mygo/ui"
)

// The marks of the coding agents, from Simple Icons; the brands are their
// owners' trademarks. See resources/agents/LICENSE.md.

//go:embed resources/agents/*.svg
var agentSVGFiles embed.FS

func agentSVG(name string) *ui.SVG {
	data, err := agentSVGFiles.ReadFile("resources/agents/" + name + ".svg")
	if err != nil {
		panic("agent icon " + name + ": " + err.Error())
	}
	return ui.MustParseSVG(data)
}

var (
	agentIconClaude   = agentSVG("claude")
	agentIconOpenAI   = agentSVG("openai")
	agentIconGemini   = agentSVG("googlegemini")
	agentIconOpenCode = agentSVG("opencode")
	agentIconCopilot  = agentSVG("githubcopilot")
	agentIconCursor   = agentSVG("cursor")
	agentIconCline    = agentSVG("cline")
	agentIconQwen     = agentSVG("qwen")
	agentIconKimi     = agentSVG("kimi")
	agentIconAmp      = agentSVG("amp")
)
