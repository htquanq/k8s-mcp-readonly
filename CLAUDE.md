# K8s MCP Server

## Overview

A readonly Kubernetes MCP server built in Go using [mcp-go](https://github.com/mark3labs/mcp-go) and the official `client-go` library. Focused on **debugging pod logs** and **verifying K8s object specs**. Supports **multiple kubeconfig contexts** so the LLM can target different clusters. Most tools require `namespace` as an explicit parameter (user does not have cluster-wide list-namespaces permission); CRD discovery tools are cluster-scoped.

## Use Cases

1. **Debugging pod logs** — fetch and filter logs from pods/containers to diagnose issues
2. **Verifying K8s object specs** — inspect deployment specs, service configs, ingress rules, configmaps, etc.
3. **Querying CRDs** — list and inspect custom resources (cert-manager, Argo, Istio, etc.) via dynamic client

## Constraints

- **Readonly only** — no create, update, delete, or exec operations
- **Namespace-scoped** — most tools require a `namespace` parameter; exceptions: `list_contexts`, `list_api_groups`, `list_api_resources`
- **Multi-context** — every tool accepts an optional `context` param to target a specific kubeconfig context
- **Dual transport** — Streamable HTTP (Docker) + stdio (Claude Desktop)

## Tech Stack

- **Language:** Go 1.25+
- **MCP SDK:** `github.com/mark3labs/mcp-go` v0.44.1
- **K8s client:** `k8s.io/client-go` v0.35.2
- **Config:** kubeconfig auto-detection via `client-go/tools/clientcmd`

## Architecture

```text
┌─────────────────┐  stdio / HTTP    ┌──────────────────────────┐
│   MCP Client    │ ──────────────── │  MCP Server (mcp-go)     │
│ (Claude, etc.)  │                  │  stdio or :8080/mcp      │
└─────────────────┘                  └────────────┬─────────────┘
                                                  │
                                     ┌────────────▼─────────────┐
                                     │     MCP Tool Router      │
                                     │  (internal/tools/)       │
                                     │                          │
                                     │  register.go             │
                                     │   ├── contexts.go        │
                                     │   ├── pods.go            │
                                     │   ├── deployments.go     │
                                     │   ├── services.go        │
                                     │   ├── events.go          │
                                     │   ├── configmaps.go      │
                                     │   ├── jobs.go            │
                                     │   ├── ingresses.go       │
                                     │   └── custom_resources.go│
                                     └────────────┬─────────────┘
                                                  │
                                     ┌────────────▼─────────────┐
                                     │   ClientFactory          │
                                     │  (internal/k8s/)         │
                                     │   per-context caching    │
                                     └────────────┬─────────────┘
                                                  │ kubeconfig
                                     ┌────────────▼─────────────┐
                                     │   Kubernetes API Server  │
                                     │   (any context/cluster)  │
                                     └──────────────────────────┘
```

### Key Design Decisions

- **ClientFactory** — lazily creates and caches `kubernetes.Interface` + `dynamic.Interface` per context name; thread-safe
- **`context` param on every tool** — optional; defaults to current kubeconfig context if omitted
- **`list_contexts` tool** — lets the LLM discover available contexts before querying
- **ManagedFields stripped** — all `get_*` handlers remove `.metadata.managedFields` to reduce noise
- **Structured summaries for list tools** — curated JSON summaries for readability
- **Response truncation** — 128KB cap via `truncatedResult()` / `marshalJSON()`
- **InjectClient()** — allows tests to inject fake clientsets into the factory

## Project Structure

```text
k8s-mcp/
├── CLAUDE.md                        # This file — project context for AI and team
├── Dockerfile                       # Multi-stage build: golang:1.25 → alpine:3.20
├── docker-compose.yml               # Docker deployment with kubeconfig mount
├── .dockerignore
├── go.mod
├── go.sum
├── main.go                          # Convenience entry point (go run .)
├── cmd/
│   ├── k8s-mcp/
│   │   └── main.go                  # HTTP server (go build ./cmd/k8s-mcp)
│   └── k8s-mcp-stdio/
│       └── main.go                  # Stdio server for Claude Desktop
└── internal/
    ├── k8s/
    │   └── client.go                # ClientFactory, ListContexts(), InjectClient(), GetDynamicClient(), GetRESTMapper()
    └── tools/
        ├── register.go              # RegisterAll(s, factory) — registers all 21 tools
        ├── helpers.go               # age(), marshalJSON(), truncatedResult(), requireParams(), builtinGroups
        ├── helpers_test.go          # Unit tests for helpers
        ├── tools_test.go            # Unit + E2E readonly enforcement tests
        ├── custom_resources_test.go # CRD tool tests
        ├── contexts.go              # list_contexts
        ├── pods.go                  # list_pods, get_pod, get_pod_logs
        ├── deployments.go           # list_deployments, get_deployment
        ├── services.go              # list_services, get_service
        ├── events.go                # list_events
        ├── configmaps.go            # list_configmaps, get_configmap
        ├── jobs.go                  # list_jobs, get_job, list_cronjobs, get_cronjob
        ├── ingresses.go             # list_ingresses, get_ingress
        └── custom_resources.go      # list_api_groups, list_api_resources, list_custom_resources, get_custom_resource
```

### Adding a New Tool

1. Create `ToolName() mcp.Tool` — define params with `mcp.NewTool()`, always include `context` param
2. Create `ToolNameHandler(factory *k8s.ClientFactory) func(ctx, req) (*CallToolResult, error)`
3. Use `requireParams(req, factory, needName)` to validate and resolve the K8s client
4. Register in `register.go` via `s.AddTool(ToolName(), ToolNameHandler(factory))`

## Tools Reference (21 tools)

### Cluster

| Tool | Params | Description |
| --- | --- | --- |
| `list_contexts` | (none) | List available kubeconfig contexts |

### Log Debugging

| Tool | Params | Description |
| --- | --- | --- |
| `list_pods` | context?, namespace, labelSelector?, fieldSelector? | Pod summaries |
| `get_pod` | context?, namespace, name | Full pod spec & status |
| `get_pod_logs` | context?, namespace, name, container?, tailLines?, sinceSeconds?, previous? | Pod logs |
| `list_events` | context?, namespace, fieldSelector? | Event summaries |

### Spec Verification

| Tool | Params | Description |
| --- | --- | --- |
| `list_deployments` | context?, namespace, labelSelector? | Deployment summaries |
| `get_deployment` | context?, namespace, name | Full deployment spec |
| `list_services` | context?, namespace, labelSelector? | Service summaries |
| `get_service` | context?, namespace, name | Full service spec |
| `list_configmaps` | context?, namespace, labelSelector? | ConfigMap summaries |
| `get_configmap` | context?, namespace, name | Full configmap data |
| `list_jobs` | context?, namespace, labelSelector? | Job summaries |
| `get_job` | context?, namespace, name | Full job spec |
| `list_cronjobs` | context?, namespace, labelSelector? | CronJob summaries |
| `get_cronjob` | context?, namespace, name | Full cronjob spec |
| `list_ingresses` | context?, namespace, labelSelector? | Ingress summaries |
| `get_ingress` | context?, namespace, name | Full ingress spec |

### Custom Resources (CRDs)

| Tool | Params | Description |
| --- | --- | --- |
| `list_api_groups` | context? | Discover CRD groups (filters built-in K8s groups) |
| `list_api_resources` | context?, group | List resource types in a CRD group |
| `list_custom_resources` | context?, namespace, resource, group?, version?, labelSelector? | List CRD instances (group auto-resolved) |
| `get_custom_resource` | context?, namespace, resource, name, group?, version? | Full CRD object by name |

## Workflows

### Development

```bash
# 1. Make code changes
# 2. Build and verify
go build ./...
go vet ./...

# 3. Run tests
go test ./... -v

# 4. Run locally for manual testing
go run .
# In another terminal:
curl -s -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}'
```

### Testing

```bash
# Run all tests
go test ./... -v -count=1

# Run only unit tests for a specific resource
go test ./internal/tools/ -run TestListPods -v

# Run E2E readonly enforcement tests
go test ./internal/tools/ -run TestReadonly -v

# Run JSON output format tests
go test ./internal/tools/ -run TestJSON -v
```

### Build & Deploy (Docker HTTP server)

```bash
# Build and start
docker compose up --build -d

# Verify
curl -s -X POST http://localhost:8181/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}'

# View logs
docker compose logs -f

# Stop
docker compose down
```

### Build & Deploy (Claude Desktop stdio)

```bash
# Build the stdio binary
go build -o k8s-mcp-stdio ./cmd/k8s-mcp-stdio

# Claude Desktop config (~/.config/Claude/claude_desktop_config.json or
# ~/Library/Application Support/Claude/claude_desktop_config.json):
# {
#   "mcpServers": {
#     "k8s-mcp": {
#       "command": "/absolute/path/to/k8s-mcp-stdio"
#     }
#   }
# }

# Restart Claude Desktop to pick up changes
```

## LLM Usage Guide (Token-Efficient Patterns)

### Built-in Resources (pods, deployments, services, etc.)
→ Use the dedicated tools directly: list_pods, get_deployment, etc.

### Custom Resources (CRDs)
Optimal call pattern (fewest tokens):

1. **If you know the resource name** (e.g. user asks about "certificates"):
   → Call `list_custom_resources(namespace, resource="certificates")` directly.
   Auto-resolution handles the rest. If ambiguous, the error tells you which group to specify.

2. **If you don't know the resource name**:
   → `list_api_groups` → `list_api_resources(group=...)` → `list_custom_resources`

3. **To inspect a specific CRD instance**:
   → `get_custom_resource(namespace, resource, name)`

### Context Selection
→ Always call `list_contexts` first if you don't know which cluster to target.
→ Pass the `context` param to every subsequent call.

### Avoid
- Don't call list_api_groups if you already know the CRD group name
- Don't call list_api_resources if you already know the resource plural name
- Don't call get_custom_resource for every item in a list — summaries include status conditions

## Status

- [x] Phase 1 — Project scaffold & K8s client
- [x] Phase 2 — Log debugging tools (list_pods, get_pod, get_pod_logs, list_events)
- [x] Phase 3 — Spec verification tools (deployments, services, configmaps, jobs, cronjobs, ingresses)
- [x] Phase 4 — Polish & safety (response truncation, shared helpers, ClientFactory)
- [x] Phase 5 — Docker deployment (Dockerfile, docker-compose.yml) + stdio binary
- [x] Phase 6 — Testing (unit + E2E readonly enforcement)
- [x] Multi-context support (context param on all tools, list_contexts tool)
- [x] Phase 7 — CRD support (list_api_groups, list_api_resources, list_custom_resources, get_custom_resource)

## New Feature Requests

When the user requests a new feature, **always follow the Feature Development Workflow** defined in `.claude/skills/feature-development/SKILL.md`. The workflow covers 5 phases:

1. **Plan** — Write a task plan, get user approval
2. **Implement** — Code following existing patterns (reference `internal/tools/pods.go`)
3. **Test** — `go build ./...` → `go vet ./...` → `go test ./... -v -count=1`
4. **Update Docs** — Update this file (`CLAUDE.md`), `ANTIGRAVITY.md`, and `README.md` with new tools/changes
5. **Write Memories** — Update the following files:
   - `.claude/memory/MEMORY.md` — tool count, key files
   - `.claude/memory/architecture.md` — tools list
   - `.claude/memory/patterns.md` — any new coding patterns
   - `.claude/memory/testing.md` — test stats
   - `.claude/memory/improvements.md` — log changes under a new date heading
   - `ANTIGRAVITY.md` — mirror doc updates
   - `.agents/workflows/` — add or update workflows if a new pattern was introduced
