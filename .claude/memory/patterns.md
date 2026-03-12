# Code Patterns

## Adding a New Tool (step-by-step)

### 1. Create resource file (`internal/tools/<resource>.go`)

```go
package tools

import (
    "context"
    "fmt"

    "github.com/mark3labs/mcp-go/mcp"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "github.com/vnops/k8s-mcp/internal/k8s"
)

// --- List Tool ---

func ListFoosTool() mcp.Tool {
    return mcp.NewTool("list_foos",
        mcp.WithDescription("List foos in a namespace with summary info"),
        mcp.WithString("context", mcp.Description(contextParamDesc)),
        mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
        mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=bar)")),
    )
}

func ListFoosHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
        clientset, namespace, _, errResult := requireParams(req, factory, false)
        if errResult != nil {
            return errResult, nil
        }

        opts := metav1.ListOptions{
            LabelSelector: req.GetString("labelSelector", ""),
        }

        foos, err := clientset.SomeV1().Foos(namespace).List(ctx, opts)
        if err != nil {
            return mcp.NewToolResultError(fmt.Sprintf("failed to list foos: %v", err)), nil
        }

        type fooSummary struct {
            Name string `json:"name"`
            Age  string `json:"age"`
        }
        summaries := make([]fooSummary, 0, len(foos.Items))
        for _, f := range foos.Items {
            summaries = append(summaries, fooSummary{
                Name: f.Name,
                Age:  age(f.CreationTimestamp.Time),
            })
        }
        return marshalJSON(summaries), nil
    }
}

// --- Get Tool ---

func GetFooTool() mcp.Tool {
    return mcp.NewTool("get_foo",
        mcp.WithDescription("Get full foo spec and status"),
        mcp.WithString("context", mcp.Description(contextParamDesc)),
        mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
        mcp.WithString("name", mcp.Required(), mcp.Description("Foo name")),
    )
}

func GetFooHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
        clientset, namespace, name, errResult := requireParams(req, factory, true)
        if errResult != nil {
            return errResult, nil
        }

        foo, err := clientset.SomeV1().Foos(namespace).Get(ctx, name, metav1.GetOptions{})
        if err != nil {
            return mcp.NewToolResultError(fmt.Sprintf("failed to get foo: %v", err)), nil
        }

        foo.ManagedFields = nil  // Always strip ManagedFields
        return marshalJSON(foo), nil
    }
}
```

### 2. Register in `register.go`

```go
// Foos
s.AddTool(ListFoosTool(), ListFoosHandler(factory))
s.AddTool(GetFooTool(), GetFooHandler(factory))
```

### 3. Add tests in `tools_test.go`

For each tool, add:
- Success test (happy path)
- Missing namespace test
- Not found test (for get tools)
- Missing params test (for get tools)
- Add to `TestJSONOutputFormat` handlers map
- Update `TestReadonlyEnforcement` expected tool count

### 4. Update CLAUDE.md tools table

## Key Conventions

- **Context param:** Use `mcp.WithString("context", mcp.Description(contextParamDesc))` — the constant from helpers.go
- **Error handling:** Return `mcp.NewToolResultError(msg), nil` (not Go errors)
- **List tools:** Return curated summary structs, not raw K8s objects
- **Get tools:** Return full object but strip `ManagedFields`
- **Map keys:** Sort deterministically (use `sort.Strings()`)
- **Timestamps:** Use `formatTimestamp(t)` — handles zero values gracefully
- **Param validation:** Use `requireParams(req, factory, needName)`
- **Response size:** Use `marshalJSON()` or `truncatedResult()` — both enforce 128KB cap with UTF-8 safety
- **Handler signature:** `func(factory) func(ctx, req) (*CallToolResult, error)` — closure over factory
