package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListIngressesTool() mcp.Tool {
	return mcp.NewTool("list_ingresses",
		mcp.WithDescription("List ingresses in a namespace with hosts and paths"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListIngressesHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

		ingresses, err := clientset.NetworkingV1().Ingresses(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list ingresses: %v", err)), nil
		}
		ingresses.Items = applyLimit(ingresses.Items, limit)

		type ingressSummary struct {
			Name    string   `json:"name"`
			Class   string   `json:"class,omitempty"`
			Hosts   []string `json:"hosts"`
			Address string   `json:"address,omitempty"`
			Age     string   `json:"age"`
		}

		summaries := make([]ingressSummary, 0, len(ingresses.Items))
		for _, ing := range ingresses.Items {
			hosts := make([]string, 0)
			for _, rule := range ing.Spec.Rules {
				hosts = append(hosts, rule.Host)
			}

			var addresses []string
			for _, lb := range ing.Status.LoadBalancer.Ingress {
				if lb.IP != "" {
					addresses = append(addresses, lb.IP)
				} else if lb.Hostname != "" {
					addresses = append(addresses, lb.Hostname)
				}
			}

			class := ""
			if ing.Spec.IngressClassName != nil {
				class = *ing.Spec.IngressClassName
			}

			summaries = append(summaries, ingressSummary{
				Name:    ing.Name,
				Class:   class,
				Hosts:   hosts,
				Address: strings.Join(addresses, ","),
				Age:     age(ing.CreationTimestamp.Time),
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetIngressTool() mcp.Tool {
	return mcp.NewTool("get_ingress",
		mcp.WithDescription("Get full ingress spec including rules, TLS, and annotations"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Ingress name")),
	)
}

func GetIngressHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		ingress, err := clientset.NetworkingV1().Ingresses(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get ingress: %v", err)), nil
		}

		ingress.ManagedFields = nil
		return marshalJSON(ingress), nil
	}
}
