# MCP (Model Context Protocol) – Overview & Go Server

## What is MCP?

**Model Context Protocol (MCP)** is an open standard that defines how applications give **context** and **tools** to LLMs (like the one in Cursor). Think of it as a standard “plug” so that:

- **Servers** expose **tools** (functions the AI can call), **resources** (data/context), and **prompts** (templates).
- **Clients** (e.g. Cursor) discover and call those tools/resources so the AI can act on your data and systems.

Communication uses **JSON-RPC 2.0** over a transport (stdio, HTTP, SSE, etc.).

## How it works (high level)

```
┌─────────────┐     JSON-RPC 2.0      ┌─────────────────┐
│   Cursor    │  ◄──────────────────►  │  Your MCP       │
│   (client)  │   tools/list,          │  Server (Go)    │
│             │   tools/call, etc.     │                 │
└─────────────┘                       └─────────────────┘
```

1. Cursor starts your server (e.g. via `command` in `mcp.json`).
2. Cursor sends `tools/list` → your server returns tool names and descriptions.
3. When the user/AI wants to run something, Cursor sends `tools/call` with the tool name and arguments.
4. Your server runs the handler and returns a result (e.g. text or structured data).

## Core concepts

| Concept    | Purpose |
|-----------|---------|
| **Tools** | Functions the AI can invoke (e.g. “get weather”, “search DB”). |
| **Resources** | Read-only context (e.g. files, API data) the AI can read. |
| **Prompts** | Reusable prompt templates the client can request. |

For a first MCP server, **tools** are the main feature to implement.

## Creating your own MCP server in Go

### 1. Use the official SDK

```bash
go get github.com/modelcontextprotocol/go-sdk/mcp
```

### 2. Basic structure

1. Create an **MCP server** with name and version.
2. **Register tools** (name, description, handler function).
3. **Run** the server over a **transport**. For Cursor, **stdio** is typical: Cursor spawns your binary and talks over stdin/stdout.

### 3. Project in this repo

- **`main.go`** – Minimal MCP server that exposes a single tool (e.g. `greet`).
- **`.cursor/mcp.json`** – Cursor config so it starts this server and lists it under MCP.

### 4. Run the server locally (test without Cursor)

```bash
go run .
```

The server will listen on stdin/stdout. To talk to it you’d need an MCP client (or use Cursor).

### 5. Use in Cursor

1. Ensure `.cursor/mcp.json` is configured (see below).
2. Restart Cursor (or reload MCP).
3. In chat/composer, your server appears under MCP; the AI can then call your tools (e.g. `greet`).

## Cursor MCP configuration

1. Open **Cursor Settings → MCP** (or add a project-level config).
2. Add a server with the same shape as **`mcp-config.sample.json`** in this repo:
   - **command**: `go`
   - **args**: `["run", "."]`
   - **cwd**: absolute path to this project (e.g. `/Users/you/go/src/github.com/Allen-Career-Institute/mcp-learn`)

Alternatively, create **`.cursor/mcp.json`** in this project with the contents of `mcp-config.sample.json` (and set `cwd` to your actual path). After adding or changing the config, restart Cursor so it picks up the server.

---

## Remote MCP server (connect Cursor via URL)

You can run this server over **HTTP** so Cursor (or any MCP client) connects by **URL** instead of spawning a local process. Useful for a server on another machine, a shared team server, or the same machine without using `command`.

### 1. Run the server in HTTP mode

On the machine where the MCP server will run:

```bash
go run . -http -port 8080
```

Or with a specific host (default is `0.0.0.0`, so it listens on all interfaces):

```bash
go run . -http -port 8080 -host 0.0.0.0
```

The server listens at `http://<host>:8080` and speaks the **streamable HTTP** MCP transport (POST for requests, GET for the SSE stream).

### 2. Expose the server so Cursor can reach it

- **Same machine:** use `http://localhost:8080`.
- **LAN (e.g. another machine at home):** use `http://<this-machine-ip>:8080` (ensure firewall allows port 8080).
- **Internet (VPS, cloud, or tunnel):**
  - Deploy the binary to a VPS/cloud and open port 8080 (use HTTPS in production; see note below).
  - Or run locally and expose with a tunnel, e.g. **ngrok**: `ngrok http 8080` → use the HTTPS URL ngrok gives you.

### 3. Configure Cursor to use the remote server

In **Cursor Settings → MCP** (or in `.cursor/mcp.json`), add a server with **type** `streamableHttp` and the **url** of your server:

```json
{
  "mcpServers": {
    "mcp-learn-remote": {
      "type": "streamableHttp",
      "url": "http://YOUR_SERVER:8080"
    }
  }
}
```

Replace `YOUR_SERVER` with:

- `localhost` (server on same machine)
- Your machine’s LAN IP (e.g. `192.168.1.10`)
- Your ngrok URL (e.g. `https://abc123.ngrok.io`)
- Your VPS/cloud hostname or IP

Optional: if your server requires auth, add headers:

```json
{
  "mcpServers": {
    "mcp-learn-remote": {
      "type": "streamableHttp",
      "url": "http://YOUR_SERVER:8080",
      "headers": {
        "Authorization": "Bearer YOUR_TOKEN"
      }
    }
  }
}
```

A full example is in **`mcp-config-remote.sample.json`**.

**Quick local test:** In one terminal run `go run . -http -port 8080`. In Cursor, set the server URL to `http://localhost:8080`. Restart Cursor and use the `mcp-learn-remote` tools.

### 4. Restart Cursor

Restart Cursor (or reload MCP) so it picks up the new config. The remote server should appear in MCP and its tools (e.g. `greet`) will be available in chat/composer.

### Production note

For a server on the public internet, use **HTTPS** and, if needed, auth. The Go server here is HTTP-only; put it behind a reverse proxy (e.g. nginx, Caddy) or a tunnel that terminates TLS.

## References

- [MCP Specification](https://modelcontextprotocol.io/specification/latest)
- [MCP Concepts (tools, resources)](https://modelcontextprotocol.io/docs/concepts/tools)
- [Official Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [Cursor MCP docs](https://cursor.com/docs/context/mcp)
