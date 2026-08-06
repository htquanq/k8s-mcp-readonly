package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListDaemonSetsTool() mcp.Tool {
	return mcp.NewTool("list_daemonsets",
		mcp.WithDescription("List daemonsets in a namespace with desired/current/ready node counts and images"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListDaemonSetsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

		daemonsets, err := clientset.AppsV1().DaemonSets(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list daemonsets: %v", err)), nil
		}
		daemonsets.Items = applyLimit(daemonsets.Items, limit)

		type dsSummary struct {
			Name         string   `json:"name"`
			DesiredNodes int32    `json:"desiredNodes"`
			CurrentNodes int32    `json:"currentNodes"`
			ReadyNodes   int32    `json:"readyNodes"`
			Age          string   `json:"age"`
			Images       []string `json:"images"`
		}

		summaries := make([]dsSummary, 0, len(daemonsets.Items))
		for _, d := range daemonsets.Items {
			images := make([]string, 0, len(d.Spec.Template.Spec.Containers))
			for _, c := range d.Spec.Template.Spec.Containers {
				images = append(images, c.Image)
			}
			summaries = append(summaries, dsSummary{
				Name:         d.Name,
				DesiredNodes: d.Status.DesiredNumberScheduled,
				CurrentNodes: d.Status.CurrentNumberScheduled,
				ReadyNodes:   d.Status.NumberReady,
				Age:          age(d.CreationTimestamp.Time),
				Images:       images,
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetDaemonSetTool() mcp.Tool {
	return mcp.NewTool("get_daemonset",
		mcp.WithDescription("Get full daemonset spec including update strategy, tolerations, and conditions"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("DaemonSet name")),
	)
}

func GetDaemonSetHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		daemonset, err := clientset.AppsV1().DaemonSets(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get daemonset: %v", err)), nil
		}

		daemonset.ManagedFields = nil
		return marshalJSON(daemonset), nil
	}
}
