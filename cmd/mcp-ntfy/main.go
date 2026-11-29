package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/boscard/mcp-ntfy/internal/config"
	"github.com/boscard/mcp-ntfy/internal/mcptools"
	"github.com/boscard/mcp-ntfy/internal/ntfy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// version is set by GoReleaser via -ldflags.
var version = "dev"

func main() {
	log.SetOutput(os.Stderr)
	log.SetFlags(0)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	client := ntfy.NewClient(cfg)
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "mcp-ntfy",
		Version: version,
	}, nil)
	mcptools.Register(server, client)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	transport := &mcp.LoggingTransport{
		Transport: &mcp.StdioTransport{},
		Writer:    os.Stderr,
	}
	if err := server.Run(ctx, transport); err != nil {
		log.Fatalf("server: %v", err)
	}
}
