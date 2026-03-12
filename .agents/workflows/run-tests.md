---
description: How to build, lint, and run all tests for the k8s-mcp project. Use before committing or after making code changes.
---

# Build & Test Workflow

## 1. Build all packages
// turbo
```bash
go build ./...
```

## 2. Run static analysis
// turbo
```bash
go vet ./...
```

## 3. Run all tests
// turbo
```bash
go test ./... -v -count=1
```

## Targeted Test Commands

```bash
# Specific resource
go test ./internal/tools/ -run TestListPods -v
go test ./internal/tools/ -run TestGetCronJob -v

# E2E readonly enforcement
go test ./internal/tools/ -run TestReadonly -v

# JSON output format
go test ./internal/tools/ -run TestJSON -v

# Context routing
go test ./internal/tools/ -run TestContextRouting -v

# Helper tests (age, formatTimestamp, truncation)
go test ./internal/tools/ -run "TestAge|TestFormat|TestTruncated" -v
```

## Test Architecture

- Tests use `InjectClient()` to inject `fake.NewSimpleClientset()` — no real cluster needed
- Multi-context tests inject separate fake clients per context name
- **22 top-level tests, 62 subtests** — all passing

## Known Coverage Gaps

- `list_contexts` — needs a real kubeconfig (reads filesystem)
- `get_pod_logs` — `fake.SimpleClientset` doesn't support log streaming

## Run Locally (Manual Testing)

```bash
go run .
# Server starts on http://localhost:8080/mcp
# Test with:
curl -s -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}'
```
