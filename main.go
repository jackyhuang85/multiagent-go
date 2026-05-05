package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"my-first-agent/agents"

	"github.com/chzyer/readline"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY is required")
	}
	os.Setenv("GOOGLE_GENAI_API_KEY", apiKey)

	ctx := context.Background()
	g := genkit.Init(ctx, genkit.WithPlugins(&googlegenai.GoogleAI{}))

	model := googlegenai.GoogleAIModel(g, "gemini-3-flash-preview")
	if model == nil {
		log.Fatal("failed to get model")
	}

	// Load Manager instructions
	managerContent, _ := os.ReadFile("agents/manager/instructions.md")
	systemInstructions := string(managerContent)

	// Tools for the Manager
	allTools := agents.AllTools(g, model)

	fmt.Println("--- Multi-Agent Orchestrator ---")
	rl, err := readline.New("> ")
	if err != nil {
		log.Fatal(err)
	}
	defer rl.Close()

	for {
		line, err := rl.Readline()
		if err != nil {
			break
		}
		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}
		if strings.ToLower(input) == "exit" {
			break
		}

		resp, err := genkit.Generate(ctx, g,
			ai.WithModel(model),
			ai.WithSystem(systemInstructions),
			ai.WithPrompt(input),
			ai.WithTools(allTools...),
		)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		fmt.Println(resp.Text())
		if resp.Usage != nil {
			fmt.Printf("\n[Usage: In %d | Out %d | Tot %d]\n",
				resp.Usage.InputTokens, resp.Usage.OutputTokens, resp.Usage.TotalTokens)
		}
	}
}
