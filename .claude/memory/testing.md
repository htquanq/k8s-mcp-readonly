# Testing

## Commands

```bash
# All tests
go test ./... -v -count=1

# Specific resource tests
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

## Test Files

- `internal/tools/helpers_test.go` — unit tests for `age()`, `formatTimestamp()`, `truncatedResult()` (incl. UTF-8 safety)
- `internal/tools/tools_test.go` — tool handler tests, E2E readonly enforcement, JSON format, context routing

## Test Stats

- **22 top-level tests, 62 subtests** — all passing
- Every tool has: success + missing namespace tests
- Every `get_*` tool has: success + not found + missing params tests
- New: `labelSelector` filtering, context routing, zero-value timestamps, sorted configmap keys, UTF-8 truncation, managedFields stripping

## Testing Pattern

Tests use `InjectClient()` to inject `fake.NewSimpleClientset()` into the ClientFactory:

```go
factory := k8s.NewClientFactory()
factory.InjectClient("", fake.NewSimpleClientset(
    &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "test-pod", Namespace: "default"}},
))
```

For multi-context testing:

```go
factory := k8s.NewClientFactory()
factory.InjectClient("cluster-a", fakeA)
factory.InjectClient("cluster-b", fakeB)
```

Then call handlers directly:

```go
handler := ListPodsHandler(factory)
result, err := handler(context.Background(), makeRequest(map[string]any{
    "namespace": "default",
}))
```

## Build Verification

```bash
go build ./...
go vet ./...
```

## Coverage Gaps (known)

- `list_contexts` — cannot unit test without a real kubeconfig (reads filesystem)
- `get_pod_logs` — `fake.SimpleClientset` doesn't support log streaming
