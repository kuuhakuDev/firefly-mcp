package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/mark3labs/mcp-go/server"

	"firefly-mcp/internal/firefly"
	"firefly-mcp/internal/mcp"
)

const version = "0.1.0"

func main() {
	envFile := flag.String("env", ".env", "path to a .env file to load configuration from")
	transport := flag.String("transport", "", "MCP transport to use: stdio or http")
	addr := flag.String("addr", "", "HTTP listen address (http transport only)")
	path := flag.String("path", "", "HTTP endpoint path (http transport only)")
	flag.Parse()

	_ = godotenv.Load(*envFile)

	transportVal := firstNonEmpty(*transport, os.Getenv("FIREFLY_TRANSPORT"), "stdio")
	addrVal := firstNonEmpty(*addr, os.Getenv("FIREFLY_HTTP_ADDR"), ":8443")
	pathVal := firstNonEmpty(*path, os.Getenv("FIREFLY_HTTP_PATH"), "/mcp")

	baseURL := os.Getenv("FIREFLY_URL")
	token := os.Getenv("FIREFLY_TOKEN")
	if baseURL == "" {
		log.Fatal("FIREFLY_URL environment variable is required")
	}
	if token == "" {
		log.Fatal("FIREFLY_TOKEN environment variable is required")
	}

	opts := []firefly.Option{}
	if bp := os.Getenv("FIREFLY_BASE_PATH"); bp != "" {
		opts = append(opts, firefly.WithBasePath(bp))
	}

	client, err := firefly.NewClient(baseURL, token, opts...)
	if err != nil {
		log.Fatalf("invalid firefly configuration: %v", err)
	}

	s := server.NewMCPServer(
		"firefly-mcp",
		version,
		server.WithToolCapabilities(false),
		server.WithInstructions("MCP server for Firefly III: manage accounts, transactions, budgets, categories, bills, piggy banks and tags through the Firefly III REST API."),
	)
	mcp.NewHandler(client).Register(s)

	switch transportVal {
	case "stdio":
		if err := server.ServeStdio(s); err != nil {
			log.Fatal(err)
		}
	case "http":
		httpServer := server.NewStreamableHTTPServer(s, server.WithEndpointPath(pathVal))
		log.Printf("firefly-mcp listening on %s%s", addrVal, pathVal)
		if err := http.ListenAndServe(addrVal, httpServer); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unknown transport %q: expected stdio or http", transportVal)
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
