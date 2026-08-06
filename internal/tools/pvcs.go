package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListPVCsTool() mcp.Tool {
	return mcp.NewTool("list_pvcs",
		mcp.WithDescription("List persistent volume claims in a namespace with status, capacity, and storage class"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListPVCsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

		pvcs, err := clientset.CoreV1().PersistentVolumeClaims(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list pvcs: %v", err)), nil
		}
		pvcs.Items = applyLimit(pvcs.Items, limit)

		type pvcSummary struct {
			Name         string   `json:"name"`
			Phase        string   `json:"phase"`
			Capacity     string   `json:"capacity,omitempty"`
			AccessModes  []string `json:"accessModes"`
			StorageClass string   `json:"storageClass,omitempty"`
			VolumeName   string   `json:"volumeName,omitempty"`
			Age          string   `json:"age"`
		}

		summaries := make([]pvcSummary, 0, len(pvcs.Items))
		for _, p := range pvcs.Items {
			capacity := ""
			if q, ok := p.Status.Capacity[corev1.ResourceStorage]; ok {
				capacity = q.String()
			}
			modes := make([]string, 0, len(p.Spec.AccessModes))
			for _, m := range p.Spec.AccessModes {
				modes = append(modes, string(m))
			}
			storageClass := ""
			if p.Spec.StorageClassName != nil {
				storageClass = *p.Spec.StorageClassName
			}
			summaries = append(summaries, pvcSummary{
				Name:         p.Name,
				Phase:        string(p.Status.Phase),
				Capacity:     capacity,
				AccessModes:  modes,
				StorageClass: storageClass,
				VolumeName:   p.Spec.VolumeName,
				Age:          age(p.CreationTimestamp.Time),
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetPVCTool() mcp.Tool {
	return mcp.NewTool("get_pvc",
		mcp.WithDescription("Get full persistent volume claim spec and status"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("PersistentVolumeClaim name")),
	)
}

func GetPVCHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		pvc, err := clientset.CoreV1().PersistentVolumeClaims(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get pvc: %v", err)), nil
		}

		pvc.ManagedFields = nil
		return marshalJSON(pvc), nil
	}
}
