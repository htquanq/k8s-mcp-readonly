package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListDeploymentsTool() mcp.Tool {
	return mcp.NewTool("list_deployments",
		mcp.WithDescription("List deployments in a namespace with replica counts and images"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListDeploymentsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

		deployments, err := clientset.AppsV1().Deployments(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list deployments: %v", err)), nil
		}
		deployments.Items = applyLimit(deployments.Items, limit)

		type deploySummary struct {
			Name      string   `json:"name"`
			Ready     string   `json:"ready"`
			UpToDate  int32    `json:"upToDate"`
			Available int32    `json:"available"`
			Age       string   `json:"age"`
			Images    []string `json:"images"`
		}

		summaries := make([]deploySummary, 0, len(deployments.Items))
		for _, d := range deployments.Items {
			images := make([]string, 0, len(d.Spec.Template.Spec.Containers))
			for _, c := range d.Spec.Template.Spec.Containers {
				images = append(images, c.Image)
			}
			replicas := int32(1)
			if d.Spec.Replicas != nil {
				replicas = *d.Spec.Replicas
			}
			summaries = append(summaries, deploySummary{
				Name:      d.Name,
				Ready:     fmt.Sprintf("%d/%d", d.Status.ReadyReplicas, replicas),
				UpToDate:  d.Status.UpdatedReplicas,
				Available: d.Status.AvailableReplicas,
				Age:       age(d.CreationTimestamp.Time),
				Images:    images,
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetDeploymentTool() mcp.Tool {
	return mcp.NewTool("get_deployment",
		mcp.WithDescription("Get full deployment spec including strategy, selectors, template, and conditions"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Deployment name")),
	)
}

func GetDeploymentHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		deployment, err := clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get deployment: %v", err)), nil
		}

		deployment.ManagedFields = nil
		return marshalJSON(deployment), nil
	}
}
