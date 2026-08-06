package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListServicesTool() mcp.Tool {
	return mcp.NewTool("list_services",
		mcp.WithDescription("List services in a namespace with type, clusterIP, and ports"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListServicesHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

		services, err := clientset.CoreV1().Services(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list services: %v", err)), nil
		}
		services.Items = applyLimit(services.Items, limit)

		type portInfo struct {
			Name       string `json:"name,omitempty"`
			Port       int32  `json:"port"`
			TargetPort string `json:"targetPort"`
			Protocol   string `json:"protocol"`
			NodePort   int32  `json:"nodePort,omitempty"`
		}
		type svcSummary struct {
			Name      string            `json:"name"`
			Type      string            `json:"type"`
			ClusterIP string            `json:"clusterIP"`
			Ports     []portInfo        `json:"ports"`
			Selector  map[string]string `json:"selector,omitempty"`
			Age       string            `json:"age"`
		}

		summaries := make([]svcSummary, 0, len(services.Items))
		for _, svc := range services.Items {
			ports := make([]portInfo, 0, len(svc.Spec.Ports))
			for _, p := range svc.Spec.Ports {
				ports = append(ports, portInfo{
					Name:       p.Name,
					Port:       p.Port,
					TargetPort: p.TargetPort.String(),
					Protocol:   string(p.Protocol),
					NodePort:   p.NodePort,
				})
			}
			summaries = append(summaries, svcSummary{
				Name:      svc.Name,
				Type:      string(svc.Spec.Type),
				ClusterIP: svc.Spec.ClusterIP,
				Ports:     ports,
				Selector:  svc.Spec.Selector,
				Age:       age(svc.CreationTimestamp.Time),
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetServiceTool() mcp.Tool {
	return mcp.NewTool("get_service",
		mcp.WithDescription("Get full service spec including ports, selector, and endpoints"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Service name")),
	)
}

func GetServiceHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		service, err := clientset.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get service: %v", err)), nil
		}

		service.ManagedFields = nil
		return marshalJSON(service), nil
	}
}
