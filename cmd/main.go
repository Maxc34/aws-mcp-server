package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/maxc34/aws-mcp-server/internal/config"
	"github.com/maxc34/aws-mcp-server/internal/logging"
	"github.com/maxc34/aws-mcp-server/pkg/aws"
	"github.com/maxc34/aws-mcp-server/pkg/mcp"
)

func main() {
	// Initialize logger
	logger := logging.NewLogger("info", "text")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.WithError(err).Fatal("Failed to load configuration")
	}

	// Initialize AWS client
	awsClient, err := aws.NewClient(cfg.AWS.Region, "", logger)
	if err != nil {
		logger.WithError(err).Fatal("Failed to initialize AWS client")
	}

	// Test AWS connectivity
	if err := awsClient.HealthCheck(context.Background()); err != nil {
		logger.WithError(err).Fatal("AWS health check failed")
	}

	logger.Info("AWS connectivity verified")

	// Create MCP server
	server := mcp.NewServer(cfg, awsClient, logger.Logger)

	logger.WithField("server_name", cfg.MCP.ServerName).
		WithField("version", cfg.MCP.Version).Info("MCP server configured successfully")

	// Setup context and signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		logger.Info("Starting AWS MCP Server")
		errChan <- server.Start(ctx)
	}()

	// Wait for signal or error
	select {
	case sig := <-sigChan:
		logger.WithField("signal", sig).Info("Received shutdown signal")
		cancel()
	case err := <-errChan:
		if err != nil {
			logger.WithError(err).Error("Server error")
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
			os.Exit(1)
		}
	}

	logger.Info("AWS MCP Server stopped")
}
