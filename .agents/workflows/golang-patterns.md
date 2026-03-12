---
description: Idiomatic Go patterns, best practices, and conventions for this project. Use when writing, reviewing, or refactoring Go code.
---

# Go Development Patterns

## Core Principles

1. **Simplicity & Clarity** — Code should be obvious. Favor direct `if err != nil` checks over clever abstractions.
2. **Make the Zero Value Useful** — Design types so they work without explicit initialization (e.g., `sync.Mutex`, `bytes.Buffer`).
3. **Accept Interfaces, Return Structs** — Functions accept interface params (e.g., `io.Reader`), return concrete types.
4. **Return Early** — Handle errors first, keep the happy path unindented.

## Error Handling

```go
// Always wrap errors with context
return nil, fmt.Errorf("get user %s: %w", id, err)

// Use sentinel errors for common cases
var ErrNotFound = errors.New("resource not found")

// Check with errors.Is / errors.As, never == comparison
if errors.Is(err, sql.ErrNoRows) { ... }

// Never ignore errors silently
result, err := doSomething()  // handle err
```

## Concurrency

- **Worker pools**: `sync.WaitGroup` + channel range loop
- **Timeouts**: Always wrap with `context.WithTimeout`
- **Graceful shutdown**: `signal.Notify` + `server.Shutdown(ctx)`
- **errgroup**: For coordinated goroutines with error propagation
- **Avoid goroutine leaks**: Use buffered channels + `select` with `ctx.Done()`

## Interface Design

- Keep interfaces small (1-2 methods ideal)
- Define interfaces where they're *consumed*, not where they're implemented
- Use type assertions for optional behavior: `if f, ok := w.(Flusher); ok { ... }`

## Package Organization

```
cmd/           # Entry points
internal/      # Private packages
pkg/           # Public libraries (if any)
testdata/      # Test fixtures
```

- Package names: short, lowercase, no underscores
- Avoid package-level mutable state — use dependency injection

## Performance

- **Preallocate slices**: `make([]T, 0, len(items))`
- **String building**: Use `strings.Builder` or `strings.Join`, not `+=` in loops
- **sync.Pool**: For frequently allocated temporary objects

## Struct Design

- **Functional Options**: `NewServer(addr, WithTimeout(60*time.Second))` pattern
- **Embedding**: Use for composition, not inheritance
- **Pointer vs Value receivers**: Pick one style per type and be consistent

## Anti-Patterns to Avoid

- Naked returns in long functions
- `panic()` for control flow (use `error` returns)
- Storing `context.Context` in structs (pass as first param)
- Mixing value and pointer receivers on the same type

## Tooling

```bash
go build ./...          # build
go vet ./...            # static analysis
go test -race ./...     # test with race detector
go mod tidy             # clean dependencies
gofmt -w .              # format
```
