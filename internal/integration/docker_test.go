//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type executeGoOutput struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
	Image    string `json:"image"`
	TimedOut bool   `json:"timed_out"`
}

func TestDockerImageExecuteGo(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker command not available")
	}
	image := os.Getenv("GO_RUNNER_TEST_IMAGE")
	if strings.TrimSpace(image) == "" {
		image = "go-runner-mcp:test"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "run", "-i", "--rm", image)

	var stderr strings.Builder
	cmd.Stderr = &stderr

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "integration-test-client",
		Version: "v0.1.0",
	}, nil)

	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatalf("connect to dockerized mcp server: %v (stderr: %s)", err, stderr.String())
	}
	defer session.Close()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "execute_go",
		Arguments: map[string]any{
			"code":       "package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"ok\")}",
			"timeout_ms": 5000,
		},
	})
	if err != nil {
		t.Fatalf("execute_go call failed: %v (stderr: %s)", err, stderr.String())
	}

	if result.IsError {
		t.Fatalf("expected successful response, got IsError=true with content=%v (stderr: %s)", result.Content, stderr.String())
	}

	if len(result.Content) == 0 {
		t.Fatalf("expected response content")
	}

	content, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected text content, got %T", result.Content[0])
	}

	var output executeGoOutput
	if err := json.Unmarshal([]byte(content.Text), &output); err != nil {
		t.Fatalf("parse execute_go output: %v; raw=%s", err, content.Text)
	}

	if output.ExitCode != 0 {
		t.Fatalf("expected exit_code=0, got %d, stderr=%q", output.ExitCode, output.Stderr)
	}
	if output.TimedOut {
		t.Fatalf("expected timed_out=false")
	}
	if !strings.Contains(output.Stdout, "ok") {
		t.Fatalf("expected stdout to contain ok, got %q", output.Stdout)
	}
	if strings.TrimSpace(output.Image) == "" {
		t.Fatalf("expected image in output (e.g. local)")
	}
}
