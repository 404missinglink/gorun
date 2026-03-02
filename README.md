# go-code-runner MCP server

Local MCP server that exposes one tool, `execute_go`, and runs untrusted Go snippets inside the same container (no Docker-in-Docker, no host mounts).

## Features

- MCP over stdio using the official Go SDK (`github.com/modelcontextprotocol/go-sdk/mcp`)
- Tool: `execute_go`
- Build and run entirely in-container:
  - writes user code to a temp dir, runs `go build`, then executes the binary in a subprocess with timeout
- No Docker socket or host volume mounts required
- Timeout handling with actionable MCP tool errors (`isError: true`)
- Structured output fields for stdout/stderr/exit code/duration/image

## Prerequisites

- Docker (only to run the MCP server image)

## Quick start (single Docker image)

1. Build the MCP server image:

```bash
docker build -t go-runner-mcp:latest .
```

2. Run it:

```bash
docker run -i --rm go-runner-mcp:latest
```

3. Add this to your MCP client config (Cursor, Claude Desktop, etc.):

```json
{
  "mcpServers": {
    "go-code-runner": {
      "command": "docker",
      "args": ["run", "-i", "--rm", "go-runner-mcp:latest"]
    }
  }
}
```

## Tool contract

### Tool: `execute_go`

Input:

```json
{
  "code": "package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"hello\")}",
  "timeout_ms": 5000
}
```

Response text content is JSON, for example:

```json
{
  "stdout": "hello\n",
  "stderr": "",
  "exit_code": 0,
  "duration_ms": 120,
  "image": "local",
  "timed_out": false
}
```

On execution/validation failures, the tool returns `isError: true` with actionable feedback.

## Configuration

Environment variables:

- `GO_RUNNER_DEFAULT_TIMEOUT_MS` (default: `5000`)
- `GO_RUNNER_MAX_TIMEOUT_MS` (default: `20000`)

Legacy env vars (`GO_RUNNER_EXECUTION_IMAGE`, `GO_RUNNER_MEMORY_LIMIT`, `GO_RUNNER_CPU_LIMIT`, `GO_RUNNER_PIDS_LIMIT`, `GO_RUNNER_WORK_DIR`, `GO_RUNNER_HOST_WORK_DIR`) are ignored; execution is in-process.

## Publishing (Docker Hub)

The GitHub Actions workflow `.github/workflows/docker-publish.yml` builds multi-arch images (linux/amd64, linux/arm64) and pushes to Docker Hub on every push to `main`.

**Required repository secrets:**

- `DOCKERHUB_USERNAME` – your Docker Hub username
- `DOCKERHUB_TOKEN` – a Docker Hub access token (Settings > Security > Access tokens)

After the first successful run, anyone can pull:

```bash
docker pull <your-dockerhub-username>/go-runner-mcp:latest
```

## Testing

Unit tests:

```bash
go test ./...
```

Docker integration test:

```bash
./scripts/test-docker-mcp.sh
```

This builds `go-runner-mcp:test` and runs `go test -tags=integration ./internal/integration` against the real container over stdio (no socket or volumes).

## Security notes and limitations

- Code runs in a subprocess inside the same container as the MCP server, with timeout and temp-dir isolation only.
- For stronger isolation, run the MCP server in a dedicated container or VM and treat it as a single trust boundary.
- `execute_go` expects runnable `package main` code.
- Long-running or resource-intensive snippets are constrained by timeout.
