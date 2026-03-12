# K8s MCP Server - Antigravity Knowledge Base

This file provides context about the `k8s-mcp-readonly` repository, specifically tailored to help the Antigravity agent understand the codebase and its capabilities without needing to explore every Go file.

## Overview

The repository is a Go-based Model Context Protocol (MCP) server that provides **read-only** interactions with Kubernetes clusters. It uses the official `client-go` library and `github.com/mark3labs/mcp-go`.

It is intended to help language models debug K8s workloads and inspect resources without any mutation capabilities.

## Architecture & Principles

1.  **Read-Only Focus**: The core principle is safety. Clients can only list or get resources. No creates, updates, deletes, or execs.
2.  **Multi-Context Support**: The server handles multiple Kubernetes contexts. It lazy-loads K8s clients (both typed and dynamic) per context name using a thread-safe `ClientFactory`.
3.  **Namespace Scoping**: Most operations require a namespace. Discovery operations (like contexts and CRD groups) are cluster-scoped.
4.  **Token Efficiency**:
    *   Responses are truncated to 128KB to prevent overwhelming LLM context windows.
    *   Noisy fields, specifically `.metadata.managedFields`, are aggressively stripped before marshaling.
    *   List operations (`list_pods`, etc.) return structured, curated JSON summaries rather than full K8s API objects.

## Important Directories

*   `cmd/k8s-mcp/`: HTTP server entrypoint (Docker deploy).
*   `cmd/k8s-mcp-stdio/`: Standard I/O server entrypoint (Claude Desktop or local execution).
*   `internal/k8s/`: Contains `client.go`, which manages the `ClientFactory` for caching context connections.
*   `internal/tools/`: The core logic. Contains the MCP tool definitions (`register.go`) and the specific handler logic for each resource type (e.g., `pods.go`, `deployments.go`, `custom_resources.go`).

## Capabilities (MCP Tools)

The server exposes 21 read-only operation tools across logical K8s categories. *Every tool accepts an optional `context` parameter to target a specific cluster.*

### Available Tools

*   **Cluster Discovery**: `list_contexts`
*   **Debugging/Workloads**: `list_pods`, `get_pod`, `get_pod_logs`, `list_events`, `list_deployments`, `get_deployment`, `list_jobs`, `get_job`, `list_cronjobs`, `get_cronjob`
*   **Configuration**: `list_configmaps`, `get_configmap`
*   **Networking**: `list_services`, `get_service`, `list_ingresses`, `get_ingress`
*   **Custom Resources (CRDs)**: `list_api_groups`, `list_api_resources`, `list_custom_resources`, `get_custom_resource`

## Interaction Patterns for LLMs

1.  **Determine the Cluster**: Use `list_contexts` if the user hasn't specified one, explicitly passing `context=...` to future calls.
2.  **Prefer Specific Tools**: Use `get_pod_logs` or `list_deployments` directly instead of trying to genericize through CRD tools.
3.  **CRD Workflow**: If querying CRDs (`cert-manager`, `ArgoCD`, etc.), use `list_custom_resources` with the resource plural name (e.g., `certificates`). Only use `list_api_groups` and `list_api_resources` if the exact resource name or group is unknown.
4.  **Avoid Fetching Everything**: Avoid calling `get_*` in a tight loop over results from `list_*`. The summaries returned by the list operations are designed to contain the most relevant status information (like Conditions).

## Development Commands

*   Build all: `go build ./...`
*   Test all: `go test ./... -v`
*   Run HTTP server locally: `go run .` (Starts on `http://localhost:8080/mcp`)

## New Feature Requests

When the user requests a new feature, **always follow the Feature Development Workflow** defined in `.agents/workflows/feature-development.md`. The workflow covers 5 phases:

1. **Plan** — Write a task plan, get user approval
2. **Implement** — Code following existing patterns (reference `internal/tools/pods.go`)
3. **Test** — `go build ./...` → `go vet ./...` → `go test ./... -v -count=1`
4. **Update Docs** — Update this file (`ANTIGRAVITY.md`), `CLAUDE.md`, and `README.md` with new tools/changes
5. **Write Memories** — Update the following files:
   - `ANTIGRAVITY.md` — tool count, capabilities list
   - `.agents/workflows/` — add or update workflows if a new pattern was introduced
   - `.agents/workflows/run-tests.md` — if new test commands are needed
   - `.agents/workflows/add-k8s-tool.md` — if the tool-adding pattern changed
   - `CLAUDE.md` — mirror doc updates
   - `.claude/memory/` — update MEMORY.md, architecture.md, patterns.md, testing.md, improvements.md
