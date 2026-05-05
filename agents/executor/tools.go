package executor

import (
	"os/exec"
	"runtime"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

type RunScriptInput struct {
	Command string `json:"command" description:"The shell command to execute"`
}

type RunScriptOutput struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Error  string `json:"error,omitempty"`
}

func DefineRunScriptTool(g *genkit.Genkit) *ai.ToolDef[RunScriptInput, RunScriptOutput] {
	return genkit.DefineTool(
		g,
		"runScript",
		"Executes a shell command on the local system.",
		func(ctx *ai.ToolContext, input RunScriptInput) (RunScriptOutput, error) {
			var cmd *exec.Cmd
			if runtime.GOOS == "windows" {
				cmd = exec.CommandContext(ctx.Context, "cmd", "/C", input.Command)
			} else {
				cmd = exec.CommandContext(ctx.Context, "sh", "-c", input.Command)
			}
			stdout, err := cmd.Output()
			output := RunScriptOutput{Stdout: string(stdout)}
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					output.Stderr = string(exitErr.Stderr)
				}
				output.Error = err.Error()
			}
			return output, nil
		},
	)
}
