package tools

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/vnops/k8s-mcp/internal/k8s"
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
