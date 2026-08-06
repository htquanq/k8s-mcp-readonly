package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListStatefulSetsTool() mcp.Tool {
	return mcp.NewTool("list_statefulsets",
		mcp.WithDescription("List statefulsets in a namespace with replica counts and images"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListStatefulSetsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

		statefulsets, err := clientset.AppsV1().StatefulSets(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list statefulsets: %v", err)), nil
		}
		statefulsets.Items = applyLimit(statefulsets.Items, limit)

		type stsSummary struct {
			Name     string   `json:"name"`
			Ready    string   `json:"ready"`
			Replicas int32    `json:"replicas"`
			Age      string   `json:"age"`
			Images   []string `json:"images"`
		}

		summaries := make([]stsSummary, 0, len(statefulsets.Items))
		for _, s := range statefulsets.Items {
			images := make([]string, 0, len(s.Spec.Template.Spec.Containers))
			for _, c := range s.Spec.Template.Spec.Containers {
				images = append(images, c.Image)
			}
			replicas := int32(1)
			if s.Spec.Replicas != nil {
				replicas = *s.Spec.Replicas
			}
			summaries = append(summaries, stsSummary{
				Name:     s.Name,
				Ready:    fmt.Sprintf("%d/%d", s.Status.ReadyReplicas, replicas),
				Replicas: replicas,
				Age:      age(s.CreationTimestamp.Time),
				Images:   images,
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetStatefulSetTool() mcp.Tool {
	return mcp.NewTool("get_statefulset",
		mcp.WithDescription("Get full statefulset spec including update strategy, volume claim templates, and conditions"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("StatefulSet name")),
	)
}

func GetStatefulSetHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		statefulset, err := clientset.AppsV1().StatefulSets(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get statefulset: %v", err)), nil
		}

		statefulset.ManagedFields = nil
		return marshalJSON(statefulset), nil
	}
}
