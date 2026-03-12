---
description: Go testing patterns including table-driven tests, subtests, benchmarks, fuzzing, and test coverage. Follow TDD methodology with idiomatic Go practices.
---

# Go Testing Patterns

## TDD Workflow

```
RED     → Write a failing test first
GREEN   → Write minimal code to pass it
REFACTOR → Improve code while keeping tests green
```

## Table-Driven Tests (Standard Pattern)

```go
func TestParseConfig(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    *Config
        wantErr bool
    }{
        {name: "valid", input: `{"host":"localhost"}`, want: &Config{Host: "localhost"}},
        {name: "invalid JSON", input: `{bad}`, wantErr: true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ParseConfig(tt.input)
            if tt.wantErr {
                if err == nil { t.Error("expected error") }
                return
            }
            if err != nil { t.Fatalf("unexpected error: %v", err) }
            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("got %+v; want %+v", got, tt.want)
            }
        })
    }
}
```

## Test Helpers

```go
func setupTestDB(t *testing.T) *sql.DB {
    t.Helper()
    db, err := sql.Open("sqlite3", ":memory:")
    if err != nil { t.Fatalf("open db: %v", err) }
    t.Cleanup(func() { db.Close() })
    return db
}
```

- Always call `t.Helper()` in helper functions
- Use `t.Cleanup()` for teardown
- Use `t.TempDir()` for temporary files
- Use `t.Parallel()` for independent tests

## Mocking with Interfaces

```go
type MockRepo struct {
    GetUserFunc func(id string) (*User, error)
}
func (m *MockRepo) GetUser(id string) (*User, error) {
    return m.GetUserFunc(id)
}
```

## Benchmarks

```go
func BenchmarkProcess(b *testing.B) {
    data := generateTestData(1000)
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        Process(data)
    }
}
// Run: go test -bench=. -benchmem ./...
```

## Fuzzing (Go 1.18+)

```go
func FuzzParseJSON(f *testing.F) {
    f.Add(`{"name": "test"}`)
    f.Fuzz(func(t *testing.T, input string) {
        result, err := Parse(input)
        if err != nil { return }
        // Property-based assertions here
        _ = result
    })
}
// Run: go test -fuzz=FuzzParseJSON -fuzztime=30s
```

## Coverage

```bash
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out     # browser view
go tool cover -func=coverage.out     # per-function summary
```

| Code Type              | Target |
|------------------------|--------|
| Critical business logic | 100%  |
| Public APIs            | 90%+   |
| General code           | 80%+   |

## Testing Commands

```bash
go test ./...                    # all tests
go test -v ./...                 # verbose
go test -run TestAdd ./...       # specific test
go test -run "TestUser/Create"   # specific subtest
go test -race ./...              # race detector
go test -count=10 ./...          # flaky test detection
```

## Best Practices

**DO:** Write tests first, use table-driven tests, test behavior not implementation, use `t.Helper()`, use `t.Parallel()`, use meaningful test names.

**DON'T:** Test private functions directly, use `time.Sleep()` in tests, ignore flaky tests, mock everything, skip error path testing.
