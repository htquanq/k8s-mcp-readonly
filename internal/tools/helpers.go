package tools

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/vnops/k8s-mcp/internal/k8s"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes"
)

const maxResponseBytes = 128 * 1024 // 128KB limit for MCP responses

// contextParamDesc is the shared description for the optional "context" parameter on every tool.
const contextParamDesc = "Kubeconfig context name (REQUIRED for correct cluster access - run list_contexts first to find the right context, e.g. 'tpicluster'). Each context connects to a different cluster with different permissions."

// age returns a human-readable age string (e.g. "2d", "3h", "5m").
func age(created time.Time) string {
	d := time.Since(created)
	switch {
	case d.Hours() >= 24*365:
		return fmt.Sprintf("%dy", int(d.Hours()/(24*365)))
	case d.Hours() >= 24:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d.Hours() >= 1:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d.Minutes() >= 1:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	default:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
}

// marshalJSON marshals v to indented JSON and returns a tool result,
// truncating if the output exceeds maxResponseBytes.
func marshalJSON(v any) *mcp.CallToolResult {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal JSON: %v", err))
	}
	return truncatedResult(string(data))
}

// truncatedResult returns a text tool result, truncating if it exceeds maxResponseBytes.
func truncatedResult(text string) *mcp.CallToolResult {
	if len(text) > maxResponseBytes {
		// Walk back to avoid splitting a multi-byte UTF-8 character.
		cut := maxResponseBytes
		for cut > 0 && text[cut]>>6 == 2 { // 10xxxxxx is a continuation byte
			cut--
		}
		text = text[:cut] + "\n\n... (truncated, response exceeded 128KB)"
	}
	return mcp.NewToolResultText(text)
}

// requireParams validates namespace (and optionally name), and resolves the
// kubernetes client from the context parameter via the ClientFactory.
func requireParams(req mcp.CallToolRequest, factory *k8s.ClientFactory, needName bool) (kubernetes.Interface, string, string, *mcp.CallToolResult) {
	context := req.GetString("context", "")
	namespace := req.GetString("namespace", "")
	if namespace == "" {
		return nil, "", "", mcp.NewToolResultError("namespace is required")
	}

	client, err := factory.GetClient(context)
	if err != nil {
		return nil, "", "", mcp.NewToolResultError(fmt.Sprintf("failed to get kubernetes client: %v", err))
	}

	if needName {
		name := req.GetString("name", "")
		if name == "" {
			return nil, "", "", mcp.NewToolResultError("namespace and name are required")
		}
		return client, namespace, name, nil
	}
	return client, namespace, "", nil
}

// defaultListLimit caps unbounded list calls to a single page of results.
// We intentionally do not follow the Continue token returned alongside
// Limit — an MCP tool response must stay bounded, and a caller that needs
// more can narrow the query with a label/field selector.
const defaultListLimit = 200

// getLimit returns the "limit" param from the request, defaulting to
// defaultListLimit. Used to set metav1.ListOptions.Limit on list calls.
// GetInt only substitutes the default when the key is absent, so an explicit
// non-positive value (e.g. limit=0 or limit=-1) is clamped here too —
// otherwise ListOptions.Limit=0 means "unbounded" to the API server.
func getLimit(req mcp.CallToolRequest) int64 {
	limit := req.GetInt("limit", defaultListLimit)
	if limit <= 0 {
		limit = defaultListLimit
	}
	return int64(limit)
}

// applyLimit truncates items to at most limit entries. This backstops the
// metav1.ListOptions.Limit sent to the API server: a real K8s API server
// honors Limit, but the fake clientset used in tests does not, so handlers
// apply this client-side cap too — keeping behavior correct and testable
// everywhere.
func applyLimit[T any](items []T, limit int64) []T {
	if limit > 0 && int64(len(items)) > limit {
		return items[:limit]
	}
	return items
}

// formatTimestamp formats a time.Time for JSON output.
// Returns empty string for zero-value timestamps instead of "0001-01-01T00:00:00Z".
func formatTimestamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02T15:04:05Z")
}

// stripUnstructuredManagedFields removes .metadata.managedFields from unstructured objects.
func stripUnstructuredManagedFields(obj map[string]any) {
	if metadata, ok := obj["metadata"].(map[string]any); ok {
		delete(metadata, "managedFields")
	}
}

// checkBlockedGVR is the generic-tool counterpart to checkBlockedResource
// (defined in custom_resources.go, the single source of truth for the
// secrets denylist — matching is on the plural resource name alone,
// case-insensitively, which already covers the core/v1 Secrets GVR
// regardless of how group/version are spelled).
func checkBlockedGVR(gvr schema.GroupVersionResource) error {
	return checkBlockedResource(gvr.Resource)
}

// builtinGroups is the set of core K8s API groups filtered from list_api_groups.
var builtinGroups = map[string]bool{
	"":                             true,
	"admissionregistration.k8s.io": true,
	"apiextensions.k8s.io":         true,
	"apiregistration.k8s.io":       true,
	"apps":                         true,
	"authentication.k8s.io":        true,
	"authorization.k8s.io":         true,
	"autoscaling":                  true,
	"batch":                        true,
	"certificates.k8s.io":          true,
	"coordination.k8s.io":          true,
	"discovery.k8s.io":             true,
	"events.k8s.io":                true,
	"flowcontrol.apiserver.k8s.io": true,
	"networking.k8s.io":            true,
	"node.k8s.io":                  true,
	"policy":                       true,
	"rbac.authorization.k8s.io":    true,
	"scheduling.k8s.io":            true,
	"storage.k8s.io":               true,
	"storagemigration.k8s.io":      true,
}
