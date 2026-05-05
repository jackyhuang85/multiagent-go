package agents

import (
	"my-first-agent/agents/executor"
	"my-first-agent/agents/gmail"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// AllTools returns high-level tools for the Manager.
func AllTools(g *genkit.Genkit, model ai.Model) []ai.ToolRef {
	return []ai.ToolRef{
		executor.DefineRunScriptTool(g),
		gmail.DefineGmailAgentTool(g, model),
	}
}
