package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

// --- list_api_groups ---

func ListAPIGroupsTool() mcp.Tool {
	return mcp.NewTool("list_api_groups",
		mcp.WithDescription("List CRD API groups available on the cluster (filters out built-in K8s groups). "+
			"Common CRD groups: cert-manager.io (certificates), argoproj.io (workflows/applications), "+
			"networking.istio.io (virtualservices), monitoring.coreos.com (prometheusrules), "+
			"external-secrets.io (externalsecrets), keda.sh (scaledobjects)"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
	)
}

func ListAPIGroupsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ctxName := req.GetString("context", "")

		client, err := factory.GetClient(ctxName)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get kubernetes client: %v", err)), nil
		}

		groupList, err := client.Discovery().ServerGroups()
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list API groups: %v", err)), nil
		}

		type groupSummary struct {
			Name             string `json:"name"`
			PreferredVersion string `json:"preferredVersion"`
		}

		var groups []groupSummary
		for _, g := range groupList.Groups {
			if builtinGroups[g.Name] {
				continue
			}
			groups = append(groups, groupSummary{
				Name:             g.Name,
				PreferredVersion: g.PreferredVersion.Version,
			})
		}

		if groups == nil {
			groups = []groupSummary{}
		}
		return marshalJSON(groups), nil
	}
}

// --- list_api_resources ---

func ListAPIResourcesTool() mcp.Tool {
	return mcp.NewTool("list_api_resources",
		mcp.WithDescription("List resource types in a CRD API group (name, kind, namespaced). "+
			"Use this to discover the plural resource name needed for list_custom_resources/get_custom_resource."),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("group", mcp.Required(), mcp.Description("API group name (e.g. cert-manager.io, argoproj.io)")),
	)
}

func ListAPIResourcesHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ctxName := req.GetString("context", "")
		group := req.GetString("group", "")
		if group == "" {
			return mcp.NewToolResultError("group is required"), nil
		}

		client, err := factory.GetClient(ctxName)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get kubernetes client: %v", err)), nil
		}

		// Discover the preferred version for the group
		groupList, err := client.Discovery().ServerGroups()
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to discover API groups: %v", err)), nil
		}

		var preferredVersion string
		for _, g := range groupList.Groups {
			if g.Name == group {
				preferredVersion = g.PreferredVersion.Version
				break
			}
		}
		if preferredVersion == "" {
			return mcp.NewToolResultError(fmt.Sprintf("API group %q not found on the cluster", group)), nil
		}

		resourceList, err := client.Discovery().ServerResourcesForGroupVersion(group + "/" + preferredVersion)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list resources for %s/%s: %v", group, preferredVersion, err)), nil
		}

		type resourceSummary struct {
			Name       string `json:"name"`
			Kind       string `json:"kind"`
			Namespaced bool   `json:"namespaced"`
		}

		var resources []resourceSummary
		for _, r := range resourceList.APIResources {
			// Skip sub-resources (e.g. pods/log, pods/status)
			if strings.Contains(r.Name, "/") {
				continue
			}
			// Only include resources that support list or get
			hasListOrGet := false
			for _, verb := range r.Verbs {
				if verb == "list" || verb == "get" {
					hasListOrGet = true
					break
				}
			}
			if !hasListOrGet {
				continue
			}
			resources = append(resources, resourceSummary{
				Name:       r.Name,
				Kind:       r.Kind,
				Namespaced: r.Namespaced,
			})
		}

		if resources == nil {
			resources = []resourceSummary{}
		}
		return marshalJSON(resources), nil
	}
}

// --- resolveGVR ---

// blockedCRDResources lists resource names that must never be reachable through
// the CRD tools, regardless of group/version, because they are explicitly out
// of scope for this readonly MCP server (see CLAUDE.md: "Secrets remain fully
// out of scope"). Matching is case-insensitive on the plural resource name.
var blockedCRDResources = map[string]bool{
	"secrets": true,
}

// checkBlockedResource returns an error if resource is on the CRD denylist.
// This is the single source of truth for the block; callers should invoke it
// at the earliest possible point (handler entry) as defense in depth, in
// addition to the check inside resolveGVR.
func checkBlockedResource(resource string) error {
	if blockedCRDResources[strings.ToLower(resource)] {
		return fmt.Errorf("secrets are intentionally not exposed by this MCP server")
	}
	return nil
}

// resolveGVR resolves a plural resource name + optional group/version to a GroupVersionResource.
// If group is omitted, uses the REST mapper for auto-resolution.
// If ambiguous, returns an error listing the exact options.
// Builtin (non-CRD) resources are never resolved here — this function only
// ever returns GVRs backed by an actual CRD group.
func resolveGVR(factory *k8s.ClientFactory, ctxName, resource, group, version string) (schema.GroupVersionResource, error) {
	if err := checkBlockedResource(resource); err != nil {
		return schema.GroupVersionResource{}, err
	}

	if group != "" && version != "" {
		return schema.GroupVersionResource{Group: group, Version: version, Resource: resource}, nil
	}

	if group != "" {
		// Have group but no version — discover preferred version
		client, err := factory.GetClient(ctxName)
		if err != nil {
			return schema.GroupVersionResource{}, err
		}
		groupList, err := client.Discovery().ServerGroups()
		if err != nil {
			return schema.GroupVersionResource{}, fmt.Errorf("failed to discover API groups: %w", err)
		}
		for _, g := range groupList.Groups {
			if g.Name == group {
				return schema.GroupVersionResource{Group: group, Version: g.PreferredVersion.Version, Resource: resource}, nil
			}
		}
		return schema.GroupVersionResource{}, fmt.Errorf("API group %q not found", group)
	}

	// No group — use REST mapper to auto-resolve
	mapper, err := factory.GetRESTMapper(ctxName)
	if err != nil {
		return schema.GroupVersionResource{}, fmt.Errorf("failed to get REST mapper: %w", err)
	}

	// Try to resolve the plural resource name
	gvrs, err := mapper.ResourcesFor(schema.GroupVersionResource{Resource: resource})
	if err != nil {
		// Try resetting and retrying (handles newly installed CRDs)
		if resettable, ok := mapper.(interface{ Reset() }); ok {
			resettable.Reset()
			gvrs, err = mapper.ResourcesFor(schema.GroupVersionResource{Resource: resource})
		}
		if err != nil {
			return schema.GroupVersionResource{}, fmt.Errorf("failed to resolve resource %q: %w", resource, err)
		}
	}

	if len(gvrs) == 0 {
		return schema.GroupVersionResource{}, fmt.Errorf("no resources found matching %q", resource)
	}

	// Filter to non-builtin groups for CRD resolution
	var crdGVRs []schema.GroupVersionResource
	for _, gvr := range gvrs {
		if !builtinGroups[gvr.Group] {
			crdGVRs = append(crdGVRs, gvr)
		}
	}

	// If filtering leaves exactly one, use it
	if len(crdGVRs) == 1 {
		return crdGVRs[0], nil
	}

	// No CRD match at all — this tool only serves CRDs, never built-in
	// resources. Do NOT fall back to the unfiltered (builtin-inclusive)
	// match list: that fallback is what let resource="secrets" reach the
	// dynamic client via the core v1 group.
	if len(crdGVRs) == 0 {
		return schema.GroupVersionResource{}, fmt.Errorf(
			"resource %q is a built-in Kubernetes resource, not a CRD", resource)
	}

	// Ambiguous — list options
	var options []string
	for _, gvr := range crdGVRs {
		options = append(options, fmt.Sprintf("group=%s version=%s", gvr.Group, gvr.Version))
	}
	return schema.GroupVersionResource{}, fmt.Errorf(
		"ambiguous resource %q matches multiple groups — specify group param: %s",
		resource, strings.Join(options, ", "),
	)
}

// --- list_custom_resources ---

func ListCustomResourcesTool() mcp.Tool {
	return mcp.NewTool("list_custom_resources",
		mcp.WithDescription("List instances of a custom resource (CRD) in a namespace. "+
			"The resource param is the plural name (e.g. certificates, virtualservices, applications). "+
			"Group is auto-resolved via REST mapper — only specify group if ambiguous. "+
			"Response includes name, kind, apiVersion, age, and status conditions."),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("resource", mcp.Required(), mcp.Description("Plural resource name (e.g. certificates, virtualservices, applications)")),
		mcp.WithString("group", mcp.Description("API group (e.g. cert-manager.io). Auto-resolved if omitted.")),
		mcp.WithString("version", mcp.Description("API version (e.g. v1). Uses preferred version if omitted.")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListCustomResourcesHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ctxName := req.GetString("context", "")
		namespace := req.GetString("namespace", "")
		if namespace == "" {
			return mcp.NewToolResultError("namespace is required"), nil
		}
		resource := req.GetString("resource", "")
		if resource == "" {
			return mcp.NewToolResultError("resource is required"), nil
		}
		if err := checkBlockedResource(resource); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		group := req.GetString("group", "")
		version := req.GetString("version", "")
		labelSelector := req.GetString("labelSelector", "")

		gvr, err := resolveGVR(factory, ctxName, resource, group, version)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		dynClient, err := factory.GetDynamicClient(ctxName)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get dynamic client: %v", err)), nil
		}

		limit := getLimit(req)
		list, err := dynClient.Resource(gvr).Namespace(namespace).List(ctx, metav1.ListOptions{
			LabelSelector: labelSelector,
			Limit:         limit,
		})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list %s: %v", resource, err)), nil
		}
		list.Items = applyLimit(list.Items, limit)

		type crSummary struct {
			Name       string `json:"name"`
			Kind       string `json:"kind"`
			APIVersion string `json:"apiVersion"`
			Age        string `json:"age"`
			Conditions any    `json:"conditions,omitempty"`
		}

		summaries := make([]crSummary, 0, len(list.Items))
		for _, item := range list.Items {
			s := crSummary{
				Name:       item.GetName(),
				Kind:       item.GetKind(),
				APIVersion: item.GetAPIVersion(),
				Age:        age(item.GetCreationTimestamp().Time),
			}

			// Extract .status.conditions if present
			if status, ok := item.Object["status"].(map[string]any); ok {
				if conds, ok := status["conditions"]; ok {
					s.Conditions = conds
				}
			}

			summaries = append(summaries, s)
		}

		return marshalJSON(summaries), nil
	}
}

// --- get_custom_resource ---

func GetCustomResourceTool() mcp.Tool {
	return mcp.NewTool("get_custom_resource",
		mcp.WithDescription("Get the full spec of a custom resource (CRD) instance by name. "+
			"Returns the complete object with managedFields stripped. "+
			"Group is auto-resolved — only specify if ambiguous."),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("resource", mcp.Required(), mcp.Description("Plural resource name (e.g. certificates, virtualservices)")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Name of the custom resource instance")),
		mcp.WithString("group", mcp.Description("API group (e.g. cert-manager.io). Auto-resolved if omitted.")),
		mcp.WithString("version", mcp.Description("API version (e.g. v1). Uses preferred version if omitted.")),
	)
}

func GetCustomResourceHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ctxName := req.GetString("context", "")
		namespace := req.GetString("namespace", "")
		if namespace == "" {
			return mcp.NewToolResultError("namespace is required"), nil
		}
		resource := req.GetString("resource", "")
		if resource == "" {
			return mcp.NewToolResultError("resource is required"), nil
		}
		if err := checkBlockedResource(resource); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name := req.GetString("name", "")
		if name == "" {
			return mcp.NewToolResultError("name is required"), nil
		}
		group := req.GetString("group", "")
		version := req.GetString("version", "")

		gvr, err := resolveGVR(factory, ctxName, resource, group, version)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		dynClient, err := factory.GetDynamicClient(ctxName)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get dynamic client: %v", err)), nil
		}

		obj, err := dynClient.Resource(gvr).Namespace(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get %s/%s: %v", resource, name, err)), nil
		}

		stripUnstructuredManagedFields(obj.Object)

		return marshalJSON(obj.Object), nil
	}
}
