package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListEventsTool() mcp.Tool {
	return mcp.NewTool("list_events",
		mcp.WithDescription("List events in a namespace. Useful for debugging scheduling failures, crashes, and resource issues"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("fieldSelector", mcp.Description("Field selector (e.g. involvedObject.name=my-pod)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListEventsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, _, errResult := requireParams(req, factory, false)
		if errResult != nil {
			return errResult, nil
		}

		limit := getLimit(req)
		opts := metav1.ListOptions{
			FieldSelector: req.GetString("fieldSelector", ""),
			Limit:         limit,
		}

		events, err := clientset.CoreV1().Events(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list events: %v", err)), nil
		}
		events.Items = applyLimit(events.Items, limit)

		type eventSummary struct {
			Type           string `json:"type"`
			Reason         string `json:"reason"`
			Object         string `json:"object"`
			Message        string `json:"message"`
			Count          int32  `json:"count"`
			FirstTimestamp string `json:"firstTimestamp"`
			LastTimestamp  string `json:"lastTimestamp"`
		}

		summaries := make([]eventSummary, 0, len(events.Items))
		for _, e := range events.Items {
			summaries = append(summaries, eventSummary{
				Type:           e.Type,
				Reason:         e.Reason,
				Object:         fmt.Sprintf("%s/%s", e.InvolvedObject.Kind, e.InvolvedObject.Name),
				Message:        e.Message,
				Count:          e.Count,
				FirstTimestamp: formatTimestamp(e.FirstTimestamp.Time),
				LastTimestamp:  formatTimestamp(e.LastTimestamp.Time),
			})
		}

		return marshalJSON(summaries), nil
	}
}
