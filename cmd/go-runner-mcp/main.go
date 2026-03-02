package main

import (
	"context"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"gorun/internal/config"
	"gorun/internal/runner"
	"gorun/internal/server"
)

func main() {
	logger := log.New(os.Stderr, "", log.LstdFlags)

	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("load config: %v", err)
	}

	s := mcp.NewServer(&mcp.Implementation{
		Name:    "go-code-runner",
		Version: "v0.1.0",
	}, nil)

	execRunner := runner.New(cfg)
	server.RegisterTools(s, cfg, execRunner)

	if err := s.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		logger.Fatalf("server run failed: %v", err)
	}
}
