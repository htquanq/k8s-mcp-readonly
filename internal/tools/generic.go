package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

// genericToolPreamble is prepended to both generic tool descriptions to steer
// the LLM toward the curated, dedicated tools whenever one exists.
const genericToolPreamble = "Generic long-tail resource access via the dynamic client. " +
	"Prefer dedicated tools (list_pods, get_deployment, list_services, etc.) for resources " +
	"they already cover — those return curated, easier-to-read summaries. " +
	"Use this tool only for resources without a dedicated tool (e.g. nodes, endpoints, " +
	"networkpolicies, resourcequotas). "

// --- list_resource ---

func ListResourceTool() mcp.Tool {
	return mcp.NewTool("list_resource",
		mcp.WithDescription(genericToolPreamble+
			"Lists instances of any Kubernetes resource by explicit group/version/resource. "+
			"Leave namespace empty for cluster-scoped resources (e.g. nodes)."),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Description("Kubernetes namespace. Leave empty for cluster-scoped resources.")),
		mcp.WithString("group", mcp.Required(), mcp.Description("API group (empty string for the core group, e.g. pods, nodes)")),
		mcp.WithString("version", mcp.Required(), mcp.Description("API version (e.g. v1)")),
		mcp.WithString("resource", mcp.Required(), mcp.Description("Plural resource name (e.g. nodes, endpoints, networkpolicies)")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListResourceHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ctxName := req.GetString("context", "")
		namespace := req.GetString("namespace", "")
		group := req.GetString("group", "")
		version := req.GetString("version", "")
		resource := req.GetString("resource", "")

		if version == "" {
			return mcp.NewToolResultError("version is required"), nil
		}
		if resource == "" {
			return mcp.NewToolResultError("resource is required"), nil
		}
		gvr := schema.GroupVersionResource{Group: group, Version: version, Resource: resource}
		if err := checkBlockedGVR(gvr); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		dynClient, err := factory.GetDynamicClient(ctxName)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get dynamic client: %v", err)), nil
		}

		labelSelector := req.GetString("labelSelector", "")
		limit := getLimit(req)
		listOpts := metav1.ListOptions{
			LabelSelector: labelSelector,
			Limit:         limit,
		}

		var list *unstructured.UnstructuredList
		if namespace != "" {
			list, err = dynClient.Resource(gvr).Namespace(namespace).List(ctx, listOpts)
		} else {
			list, err = dynClient.Resource(gvr).List(ctx, listOpts)
		}
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list %s: %v", resource, err)), nil
		}

		items := applyLimit(list.Items, limit)

		type resourceSummary struct {
			Name       string `json:"name"`
			Namespace  string `json:"namespace,omitempty"`
			Kind       string `json:"kind"`
			APIVersion string `json:"apiVersion"`
			Age        string `json:"age"`
		}

		summaries := make([]resourceSummary, 0, len(items))
		for _, item := range items {
			summaries = append(summaries, resourceSummary{
				Name:       item.GetName(),
				Namespace:  item.GetNamespace(),
				Kind:       item.GetKind(),
				APIVersion: item.GetAPIVersion(),
				Age:        age(item.GetCreationTimestamp().Time),
			})
		}

		return marshalJSON(summaries), nil
	}
}

// --- get_resource ---

func GetResourceTool() mcp.Tool {
	return mcp.NewTool("get_resource",
		mcp.WithDescription(genericToolPreamble+
			"Gets the full spec of any Kubernetes resource instance by explicit group/version/resource/name. "+
			"Leave namespace empty for cluster-scoped resources (e.g. nodes). "+
			"Returns the complete object with managedFields stripped."),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Description("Kubernetes namespace. Leave empty for cluster-scoped resources.")),
		mcp.WithString("group", mcp.Required(), mcp.Description("API group (empty string for the core group, e.g. pods, nodes)")),
		mcp.WithString("version", mcp.Required(), mcp.Description("API version (e.g. v1)")),
		mcp.WithString("resource", mcp.Required(), mcp.Description("Plural resource name (e.g. nodes, endpoints, networkpolicies)")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Name of the resource instance")),
	)
}

func GetResourceHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ctxName := req.GetString("context", "")
		namespace := req.GetString("namespace", "")
		group := req.GetString("group", "")
		version := req.GetString("version", "")
		resource := req.GetString("resource", "")
		name := req.GetString("name", "")

		if version == "" {
			return mcp.NewToolResultError("version is required"), nil
		}
		if resource == "" {
			return mcp.NewToolResultError("resource is required"), nil
		}
		if name == "" {
			return mcp.NewToolResultError("name is required"), nil
		}
		gvr := schema.GroupVersionResource{Group: group, Version: version, Resource: resource}
		if err := checkBlockedGVR(gvr); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		dynClient, err := factory.GetDynamicClient(ctxName)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get dynamic client: %v", err)), nil
		}

		var obj *unstructured.Unstructured
		if namespace != "" {
			obj, err = dynClient.Resource(gvr).Namespace(namespace).Get(ctx, name, metav1.GetOptions{})
		} else {
			obj, err = dynClient.Resource(gvr).Get(ctx, name, metav1.GetOptions{})
		}
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get %s/%s: %v", resource, name, err)), nil
		}

		stripUnstructuredManagedFields(obj.Object)

		return marshalJSON(obj.Object), nil
	}
}
