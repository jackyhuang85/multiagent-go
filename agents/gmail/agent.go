package gmail

import (
	"fmt"
	"os"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

type GmailAgentInput struct {
	Query string `json:"query" description:"The user's request related to Gmail"`
}

// DefineGmailAgentTool creates a tool that encapsulates the Gmail Agent.
func DefineGmailAgentTool(g *genkit.Genkit, model ai.Model) *ai.ToolDef[GmailAgentInput, string] {
	return genkit.DefineTool(
		g,
		"callGmailAgent",
		"Delegates Gmail-related tasks to a specialized assistant.",
		func(ctx *ai.ToolContext, input GmailAgentInput) (string, error) {
			// Initialize Gmail Service internally
			svc, err := GetService(ctx.Context)
			if err != nil {
				return "", fmt.Errorf("Gmail Agent auth error: %w", err)
			}

			// Load instructions
			content, err := os.ReadFile("agents/gmail/instructions.md")
			instructions := string(content)
			if err != nil {
				instructions = "You are a Gmail assistant. Use your tools to help the user."
			}

			// Define tools for this agent
			tools := []ai.ToolRef{
				DefineListEmailsTool(g, svc),
				DefineSendEmailTool(g, svc),
				DefineGetUserProfileTool(g, svc),
			}

			resp, err := genkit.Generate(ctx.Context, g,
				ai.WithModel(model),
				ai.WithSystem(instructions),
				ai.WithPrompt(input.Query),
				ai.WithTools(tools...),
			)
			if err != nil {
				return "", fmt.Errorf("Gmail Agent error: %w", err)
			}
			return resp.Text(), nil
		},
	)
}
