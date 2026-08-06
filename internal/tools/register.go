package tools

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/vnops/k8s-mcp/internal/k8s"
)

// withLogging wraps a tool handler to emit a structured "tool.call" log line
// on every invocation, capturing the tool name, target context/namespace,
// call duration, and error (if any). Logging always goes through the
// slog default logger, which callers configure to write to stderr so stdout
// stays reserved for the MCP JSON-RPC channel on the stdio transport.
//
// A deferred recover() guards the inner handler call so that a handler panic
// still produces the "tool.call" log line (with the panic captured in the
// error field) instead of silently skipping it. server.WithRecovery() is the
// belt to this middleware's suspenders — it stops a panic from crashing the
// process, but on its own it would bypass this log line.
func withLogging(name string, h server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (result *mcp.CallToolResult, err error) {
		start := time.Now()

		func() {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("panic in tool handler %q: %v", name, r)
					result = mcp.NewToolResultError(err.Error())
				}
			}()
			result, err = h(ctx, req)
		}()

		duration := time.Since(start)

		var errMsg string
		if err != nil {
			errMsg = err.Error()
		} else if result != nil && result.IsError {
			if len(result.Content) > 0 {
				if tc, ok := result.Content[0].(mcp.TextContent); ok {
					errMsg = tc.Text
				}
			}
		}

		attrs := []any{
			"tool", name,
			"context", req.GetString("context", ""),
		}
		if namespace := req.GetString("namespace", ""); namespace != "" {
			attrs = append(attrs, "namespace", namespace)
		}
		attrs = append(attrs, "duration_ms", duration.Milliseconds(), "error", errMsg)

		slog.Info("tool.call", attrs...)
		return result, err
	}
}

// RegisterAll registers all readonly K8s tools with the MCP server.
func RegisterAll(s *server.MCPServer, factory *k8s.ClientFactory) {
	// Cluster context tool
	s.AddTool(ListContextsTool(), withLogging("list_contexts", ListContextsHandler()))

	// Pod debugging tools
	s.AddTool(ListPodsTool(), withLogging("list_pods", ListPodsHandler(factory)))
	s.AddTool(GetPodTool(), withLogging("get_pod", GetPodHandler(factory)))
	s.AddTool(GetPodLogsTool(), withLogging("get_pod_logs", GetPodLogsHandler(factory)))

	// Events
	s.AddTool(ListEventsTool(), withLogging("list_events", ListEventsHandler(factory)))

	// Deployments
	s.AddTool(ListDeploymentsTool(), withLogging("list_deployments", ListDeploymentsHandler(factory)))
	s.AddTool(GetDeploymentTool(), withLogging("get_deployment", GetDeploymentHandler(factory)))

	// StatefulSets
	s.AddTool(ListStatefulSetsTool(), withLogging("list_statefulsets", ListStatefulSetsHandler(factory)))
	s.AddTool(GetStatefulSetTool(), withLogging("get_statefulset", GetStatefulSetHandler(factory)))

	// DaemonSets
	s.AddTool(ListDaemonSetsTool(), withLogging("list_daemonsets", ListDaemonSetsHandler(factory)))
	s.AddTool(GetDaemonSetTool(), withLogging("get_daemonset", GetDaemonSetHandler(factory)))

	// Services
	s.AddTool(ListServicesTool(), withLogging("list_services", ListServicesHandler(factory)))
	s.AddTool(GetServiceTool(), withLogging("get_service", GetServiceHandler(factory)))

	// ConfigMaps
	s.AddTool(ListConfigMapsTool(), withLogging("list_configmaps", ListConfigMapsHandler(factory)))
	s.AddTool(GetConfigMapTool(), withLogging("get_configmap", GetConfigMapHandler(factory)))

	// PersistentVolumeClaims
	s.AddTool(ListPVCsTool(), withLogging("list_pvcs", ListPVCsHandler(factory)))
	s.AddTool(GetPVCTool(), withLogging("get_pvc", GetPVCHandler(factory)))

	// Jobs & CronJobs
	s.AddTool(ListJobsTool(), withLogging("list_jobs", ListJobsHandler(factory)))
	s.AddTool(GetJobTool(), withLogging("get_job", GetJobHandler(factory)))
	s.AddTool(ListCronJobsTool(), withLogging("list_cronjobs", ListCronJobsHandler(factory)))
	s.AddTool(GetCronJobTool(), withLogging("get_cronjob", GetCronJobHandler(factory)))

	// Ingresses
	s.AddTool(ListIngressesTool(), withLogging("list_ingresses", ListIngressesHandler(factory)))
	s.AddTool(GetIngressTool(), withLogging("get_ingress", GetIngressHandler(factory)))

	// Custom Resources (CRDs)
	s.AddTool(ListAPIGroupsTool(), withLogging("list_api_groups", ListAPIGroupsHandler(factory)))
	s.AddTool(ListAPIResourcesTool(), withLogging("list_api_resources", ListAPIResourcesHandler(factory)))
	s.AddTool(ListCustomResourcesTool(), withLogging("list_custom_resources", ListCustomResourcesHandler(factory)))
	s.AddTool(GetCustomResourceTool(), withLogging("get_custom_resource", GetCustomResourceHandler(factory)))

	// Generic long-tail resource access (dynamic client)
	s.AddTool(ListResourceTool(), withLogging("list_resource", ListResourceHandler(factory)))
	s.AddTool(GetResourceTool(), withLogging("get_resource", GetResourceHandler(factory)))
}
