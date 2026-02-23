// MCP server in Go: stdio (for Cursor local) or HTTP (for remote).
//
//	stdio: go run .
//	HTTP:  go run . -http -port 8080
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	useHTTP = flag.Bool("http", true, "run as HTTP server (streamable) instead of stdio")
	port    = flag.Int("port", 8080, "port for HTTP server (only if -http)")
	host    = flag.String("host", "0.0.0.0", "host for HTTP server (only if -http)")
)

func main() {
	flag.Parse()

	server := newMCPServer()

	if *useHTTP {
		runHTTP(server)
	} else {
		runStdio(server)
	}
}

func newMCPServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "mcp-learn",
		Version: "1.0.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "greet",
		Description: "Greets a person by name. Use this when the user wants a greeting.",
	}, greetHandler)

	return server
}

func runStdio(server *mcp.Server) {
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

func runHTTP(server *mcp.Server) {
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, nil)

	addr := *host + ":" + strconv.Itoa(*port)

	log.Printf("MCP server (streamable HTTP) listening on http://%s", addr)
	log.Printf("Connect Cursor with: \"type\": \"streamableHttp\", \"url\": \"http://<this-host>:%d\"", *port)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}

// GreetParams is the input schema for the greet tool.
type GreetParams struct {
	Name string `json:"name" jsonschema:"name of the person to greet"`
}

func greetHandler(ctx context.Context, req *mcp.CallToolRequest, params GreetParams) (*mcp.CallToolResult, any, error) {
	name := "there"
	if params.Name != "" {
		name = params.Name
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: "Hello, " + name + "!"}},
	}, nil, nil
}
