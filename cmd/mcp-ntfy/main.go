package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/boscard/mcp-ntfy/internal/config"
	"github.com/boscard/mcp-ntfy/internal/mcptools"
	"github.com/boscard/mcp-ntfy/internal/ntfy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// version is set by GoReleaser via -ldflags at release build time.
var version = "dev"

func main() {
	// MCP stdio transport uses stdout for JSON-RPC. Any accidental println
	// would corrupt the protocol stream, so all logs go to stderr.
	log.SetOutput(os.Stderr)
	log.SetFlags(0)

	// --config / -c lets the MCP client (or a human) point at an explicit YAML file.
	// When omitted we fall back to NTFY_CONFIG and the default search paths.
	configPath := flag.String("config", "", "path to YAML config file (also: -c)")
	flag.StringVar(configPath, "c", "", "path to YAML config file (shorthand for --config)")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Log where settings came from — path only, never tokens or passwords.
	if cfg.SourcePath != "" {
		log.Printf("mcp-ntfy %s: loaded config from %s (env overrides file)", version, cfg.SourcePath)
	} else {
		log.Printf("mcp-ntfy %s: using env/defaults only (no config file)", version)
	}

	client := ntfy.NewClient(cfg)
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "mcp-ntfy",
		Version: version,
	}, nil)
	mcptools.Register(server, client)

	// Cancel the server when the OS asks us to stop (Ctrl+C or SIGTERM from the host).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	transport := &mcp.LoggingTransport{
		Transport: &mcp.StdioTransport{},
		Writer:    os.Stderr, // protocol on stdout; debug traffic on stderr
	}
	if err := server.Run(ctx, transport); err != nil {
		log.Fatalf("server: %v", err)
	}
}

// loadConfig chooses LoadFrom vs Load based on whether the user passed --config.
// Explicit path → must exist. Empty path → auto-discover, missing file is OK.
func loadConfig(explicitPath string) (*config.Config, error) {
	if explicitPath != "" {
		return config.LoadFrom(explicitPath)
	}
	return config.Load()
}
