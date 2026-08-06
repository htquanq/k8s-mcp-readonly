package tools

import (
	"context"
	"fmt"
	"sort"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListConfigMapsTool() mcp.Tool {
	return mcp.NewTool("list_configmaps",
		mcp.WithDescription("List configmaps in a namespace with their data keys"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListConfigMapsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, _, errResult := requireParams(req, factory, false)
		if errResult != nil {
			return errResult, nil
		}

		limit := getLimit(req)
		opts := metav1.ListOptions{
			LabelSelector: req.GetString("labelSelector", ""),
			Limit:         limit,
		}

		cms, err := clientset.CoreV1().ConfigMaps(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list configmaps: %v", err)), nil
		}
		cms.Items = applyLimit(cms.Items, limit)

		type cmSummary struct {
			Name     string   `json:"name"`
			DataKeys []string `json:"dataKeys"`
			Age      string   `json:"age"`
		}

		summaries := make([]cmSummary, 0, len(cms.Items))
		for _, cm := range cms.Items {
			keys := make([]string, 0, len(cm.Data))
			for k := range cm.Data {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			summaries = append(summaries, cmSummary{
				Name:     cm.Name,
				DataKeys: keys,
				Age:      age(cm.CreationTimestamp.Time),
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetConfigMapTool() mcp.Tool {
	return mcp.NewTool("get_configmap",
		mcp.WithDescription("Get full configmap data including all key-value pairs"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("ConfigMap name")),
	)
}

func GetConfigMapHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		cm, err := clientset.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get configmap: %v", err)), nil
		}

		cm.ManagedFields = nil
		return marshalJSON(cm), nil
	}
}
