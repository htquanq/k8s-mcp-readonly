# K8s MCP Server — Team Memory

## Quick Reference

- **What:** Readonly Kubernetes MCP server for debugging pod logs & verifying K8s object specs
- **Language:** Go 1.24+ | **MCP SDK:** mcp-go v0.44.1 | **K8s client:** client-go v0.35.2
- **Module path:** `github.com/vnops/k8s-mcp`
- **Transport:** Streamable HTTP (`:8080/mcp`) + stdio (Claude Desktop)
- **Status:** All 6 phases complete, 17 tools implemented

## Key Files

| File | Purpose |
|------|---------|
| `internal/k8s/client.go` | ClientFactory — per-context caching, InjectClient() for tests |
| `internal/tools/register.go` | RegisterAll() — wires all 17 tools to MCP server |
| `internal/tools/helpers.go` | `contextParamDesc`, `requireParams()`, `marshalJSON()`, `truncatedResult()`, `age()`, `formatTimestamp()` |
| `internal/tools/pods.go` | Reference implementation — follow this pattern for new tools |
| `cmd/k8s-mcp/main.go` | HTTP server entry point |
| `cmd/k8s-mcp-stdio/main.go` | Stdio server for Claude Desktop |
| `main.go` | Convenience entry (runs HTTP server) |

## Topic Files

- [architecture.md](architecture.md) — System architecture & design decisions
- [patterns.md](patterns.md) — Code patterns & how to add new tools
- [testing.md](testing.md) — Testing strategy, commands, coverage details
- [improvements.md](improvements.md) — Completed fixes & remaining nice-to-haves
