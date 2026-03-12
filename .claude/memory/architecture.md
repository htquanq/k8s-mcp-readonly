# Architecture

## System Overview

```
MCP Client (Claude, etc.)
    ↕ stdio or HTTP (:8080/mcp)
MCP Server (mcp-go)
    ↕
MCP Tool Router (internal/tools/)
    ↕
ClientFactory (internal/k8s/) — per-context client caching
    ↕ kubeconfig
Kubernetes API Server (any context/cluster)
```

## Core Components

### ClientFactory (`internal/k8s/client.go`)
- Thread-safe (sync.RWMutex with double-check locking)
- Lazily creates and caches `kubernetes.Interface` per context name
- Empty context string = kubeconfig default context
- `InjectClient(context, client)` — inject fake clientsets for testing
- `ListContexts()` — package-level function, reads kubeconfig directly

### Tool Router (`internal/tools/register.go`)
- `RegisterAll(server, factory)` wires all tools
- Each resource file exports: `XxxTool() mcp.Tool` + `XxxHandler(factory) handler`

### Helpers (`internal/tools/helpers.go`)
- `contextParamDesc` — shared constant for the context parameter description
- `requireParams(req, factory, needName)` → validates namespace/name, resolves K8s client
- `marshalJSON(v)` → indented JSON with 128KB truncation
- `truncatedResult(text)` → text result with 128KB cap, UTF-8 safe
- `age(time)` → human-readable duration (2d, 3h, 5m)
- `formatTimestamp(time)` → ISO 8601 string, empty for zero-value

## Design Decisions

1. **Readonly only** — no create/update/delete/exec
2. **Namespace-scoped** — every tool requires `namespace` param (no cluster-wide list)
3. **`context` param on every tool** — optional, defaults to kubeconfig current context
4. **ManagedFields stripped** — all `get_*` handlers set `obj.ManagedFields = nil`
5. **Structured summaries for list tools** — curated JSON structs, not raw K8s objects
6. **Response truncation** — 128KB cap, UTF-8 safe (walks back continuation bytes)
7. **Dual transport** — HTTP for Docker, stdio for Claude Desktop
8. **Deterministic output** — configmap data keys sorted alphabetically
9. **Zero-value timestamps** — render as empty string, not "0001-01-01T00:00:00Z"

## Tools (17 total)

### Cluster
- `list_contexts` — no factory needed, reads kubeconfig directly

### Pod Debugging
- `list_pods` (labelSelector, fieldSelector)
- `get_pod`
- `get_pod_logs` (container, tailLines, sinceSeconds, previous)
- `list_events` (fieldSelector)

### Spec Verification
- `list_deployments`, `get_deployment`
- `list_services`, `get_service`
- `list_configmaps`, `get_configmap`
- `list_jobs`, `get_job`
- `list_cronjobs`, `get_cronjob`
- `list_ingresses`, `get_ingress`
