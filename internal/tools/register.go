package tools

import (
	"github.com/mark3labs/mcp-go/server"
	"github.com/vnops/k8s-mcp/internal/k8s"
)

// RegisterAll registers all readonly K8s tools with the MCP server.
func RegisterAll(s *server.MCPServer, factory *k8s.ClientFactory) {
	// Cluster context tool
	s.AddTool(ListContextsTool(), ListContextsHandler())

	// Pod debugging tools
	s.AddTool(ListPodsTool(), ListPodsHandler(factory))
	s.AddTool(GetPodTool(), GetPodHandler(factory))
	s.AddTool(GetPodLogsTool(), GetPodLogsHandler(factory))

	// Events
	s.AddTool(ListEventsTool(), ListEventsHandler(factory))

	// Deployments
	s.AddTool(ListDeploymentsTool(), ListDeploymentsHandler(factory))
	s.AddTool(GetDeploymentTool(), GetDeploymentHandler(factory))

	// Services
	s.AddTool(ListServicesTool(), ListServicesHandler(factory))
	s.AddTool(GetServiceTool(), GetServiceHandler(factory))

	// ConfigMaps
	s.AddTool(ListConfigMapsTool(), ListConfigMapsHandler(factory))
	s.AddTool(GetConfigMapTool(), GetConfigMapHandler(factory))

	// Jobs & CronJobs
	s.AddTool(ListJobsTool(), ListJobsHandler(factory))
	s.AddTool(GetJobTool(), GetJobHandler(factory))
	s.AddTool(ListCronJobsTool(), ListCronJobsHandler(factory))
	s.AddTool(GetCronJobTool(), GetCronJobHandler(factory))

	// Ingresses
	s.AddTool(ListIngressesTool(), ListIngressesHandler(factory))
	s.AddTool(GetIngressTool(), GetIngressHandler(factory))

	// Custom Resources (CRDs)
	s.AddTool(ListAPIGroupsTool(), ListAPIGroupsHandler(factory))
	s.AddTool(ListAPIResourcesTool(), ListAPIResourcesHandler(factory))
	s.AddTool(ListCustomResourcesTool(), ListCustomResourcesHandler(factory))
	s.AddTool(GetCustomResourceTool(), GetCustomResourceHandler(factory))
}
