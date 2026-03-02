package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"gorun/internal/config"
	"gorun/internal/runner"
)

type ExecuteGoInput struct {
	Code      string   `json:"code" jsonschema:"Go source code with package main and main()"`
	TimeoutMS int      `json:"timeout_ms,omitempty" jsonschema:"Execution timeout in milliseconds"`
	Stdin     string   `json:"stdin,omitempty" jsonschema:"Standard input to pass to the program"`
	Args      []string `json:"args,omitempty" jsonschema:"Command-line arguments (os.Args[1:])"`
}

type ExecuteGoOutput struct {
	Stdout        string `json:"stdout"`
	Stderr        string `json:"stderr"`
	ExitCode      int    `json:"exit_code"`
	DurationMS    int64  `json:"duration_ms"`
	Image         string `json:"image"`
	TimedOut      bool   `json:"timed_out"`
	CompileError  bool   `json:"compile_error"`
}

func RegisterTools(s *mcp.Server, cfg config.Config, execRunner *runner.Runner) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "execute_go",
		Description: "Compile and run Go code in an in-container sandbox",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"code": map[string]any{
					"type":        "string",
					"description": "Go source code for package main",
				},
				"timeout_ms": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Execution timeout in milliseconds (1-%d)", cfg.MaxTimeoutMS),
					"minimum":     1,
					"maximum":     cfg.MaxTimeoutMS,
				},
				"stdin": map[string]any{
					"type":        "string",
					"description": "Standard input to pass to the program",
				},
				"args": map[string]any{
					"type":        "array",
					"description": "Command-line arguments (maps to os.Args[1:])",
					"items":       map[string]any{"type": "string"},
				},
			},
			"required":             []string{"code"},
			"additionalProperties": false,
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ExecuteGoInput) (*mcp.CallToolResult, ExecuteGoOutput, error) {
		if err := validateExecuteGoInput(cfg, &input); err != nil {
			return toolError(err.Error()), ExecuteGoOutput{}, nil
		}

		execResult, err := execRunner.ExecuteGo(ctx, runner.ExecuteRequest{
			Code:      input.Code,
			TimeoutMS: input.TimeoutMS,
			Stdin:     input.Stdin,
			Args:      input.Args,
		})

		output := ExecuteGoOutput{
			Stdout:       execResult.Stdout,
			Stderr:       execResult.Stderr,
			ExitCode:     execResult.ExitCode,
			DurationMS:   execResult.DurationMS,
			Image:        execResult.Image,
			TimedOut:     execResult.TimedOut,
			CompileError: execResult.CompileError,
		}

		if err == nil {
			return toolSuccess(output), output, nil
		}

		var detail string
		switch {
		case errors.Is(err, runner.ErrTimeout):
			detail = "Execution timed out. Increase timeout_ms or simplify the snippet."
		case errors.Is(err, runner.ErrInvalidInput):
			detail = err.Error()
		case errors.Is(err, runner.ErrCompile):
			detail = "Compilation failed. Fix compile errors in the snippet and retry."
		default:
			detail = "Execution failed."
		}
		return toolError(detail, output), output, nil
	})
}

func validateExecuteGoInput(cfg config.Config, input *ExecuteGoInput) error {
	input.Code = strings.TrimSpace(input.Code)
	if input.Code == "" {
		return fmt.Errorf("`code` must be a non-empty string")
	}
	if input.TimeoutMS < 0 {
		return fmt.Errorf("`timeout_ms` must be a positive integer")
	}
	if input.TimeoutMS > cfg.MaxTimeoutMS {
		return fmt.Errorf("`timeout_ms` exceeds configured max (%d)", cfg.MaxTimeoutMS)
	}
	return nil
}

func toolSuccess(output ExecuteGoOutput) *mcp.CallToolResult {
	text := summarizeOutput(output)
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
		IsError: false,
	}
}

func toolError(message string, output ...ExecuteGoOutput) *mcp.CallToolResult {
	content := message
	if len(output) > 0 {
		content = message + "\n\n" + summarizeOutput(output[0])
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
		IsError: true,
	}
}

func summarizeOutput(output ExecuteGoOutput) string {
	payload, _ := json.MarshalIndent(output, "", "  ")
	return string(payload)
}
