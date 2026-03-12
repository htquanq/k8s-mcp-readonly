# k8s-mcp

A readonly [MCP](https://modelcontextprotocol.io/) server that lets LLMs query Kubernetes clusters — inspect pods, read logs, check deployments, and explore CRDs, all without mutating anything.

## What It Does

Give Claude (or any MCP client) access to your Kubernetes clusters for:

- **Debug pod issues** — fetch logs, check container status, review events
- **Verify specs** — inspect deployments, services, ingresses, configmaps, jobs
- **Query CRDs** — list and inspect cert-manager certificates, Argo applications, Istio resources, etc.

All operations are **strictly readonly**. No create, update, delete, or exec.

## Architecture

```mermaid
graph LR
    Client["MCP Client<br/>(Claude, etc.)"]
    Server["MCP Server<br/>(mcp-go)"]
    Router["Tool Router<br/>21 readonly tools"]
    Factory["ClientFactory<br/>per-context caching"]
    K8s["Kubernetes<br/>API Server"]

    Client -- "stdio / HTTP" --> Server
    Server --> Router
    Router --> Factory
    Factory -- "kubeconfig" --> K8s

    style Client fill:#f0f4ff,stroke:#4a6fa5,color:#1a1a2e
    style Server fill:#e8f5e9,stroke:#2e7d32,color:#1a1a2e
    style Router fill:#fff3e0,stroke:#e65100,color:#1a1a2e
    style Factory fill:#fce4ec,stroke:#c62828,color:#1a1a2e
    style K8s fill:#e3f2fd,stroke:#1565c0,color:#1a1a2e
```

### Request Flow

```mermaid
graph TD
    A["LLM calls tool<br/>(e.g. list_pods)"] --> B{Built-in<br/>resource?}
    B -- Yes --> C["Typed Client<br/>(kubernetes.Interface)"]
    B -- No --> D{CRD tool?}
    D -- Yes --> E["Dynamic Client<br/>+ REST Mapper"]
    E --> F["Auto-resolve GVR<br/>(group optional)"]
    C --> G["Kubernetes API"]
    F --> G
    G --> H["JSON Response<br/>(128KB max, managedFields stripped)"]

    style A fill:#f0f4ff,stroke:#4a6fa5,color:#1a1a2e
    style B fill:#fff3e0,stroke:#e65100,color:#1a1a2e
    style D fill:#fff3e0,stroke:#e65100,color:#1a1a2e
    style C fill:#e8f5e9,stroke:#2e7d32,color:#1a1a2e
    style E fill:#e8f5e9,stroke:#2e7d32,color:#1a1a2e
    style F fill:#fce4ec,stroke:#c62828,color:#1a1a2e
    style G fill:#e3f2fd,stroke:#1565c0,color:#1a1a2e
    style H fill:#f3e5f5,stroke:#6a1b9a,color:#1a1a2e
```

### Multi-Context Support

```mermaid
graph LR
    LLM["LLM"]
    MCP["k8s-mcp"]
    A["Cluster A"]
    B["Cluster B"]
    C["Cluster C"]

    LLM -- "context=cluster-a" --> MCP
    LLM -- "context=cluster-b" --> MCP
    LLM -- "context=cluster-c" --> MCP
    MCP --> A
    MCP --> B
    MCP --> C

    style LLM fill:#f0f4ff,stroke:#4a6fa5,color:#1a1a2e
    style MCP fill:#e8f5e9,stroke:#2e7d32,color:#1a1a2e
    style A fill:#e3f2fd,stroke:#1565c0,color:#1a1a2e
    style B fill:#e3f2fd,stroke:#1565c0,color:#1a1a2e
    style C fill:#e3f2fd,stroke:#1565c0,color:#1a1a2e
```

## 21 Tools

| Category    | Tools                                                                                            |
| ----------- | ------------------------------------------------------------------------------------------------ |
| Cluster     | `list_contexts`                                                                                  |
| Pods & Logs | `list_pods`, `get_pod`, `get_pod_logs`, `list_events`                                            |
| Workloads   | `list_deployments`, `get_deployment`, `list_jobs`, `get_job`, `list_cronjobs`, `get_cronjob`     |
| Networking  | `list_services`, `get_service`, `list_ingresses`, `get_ingress`                                  |
| Config      | `list_configmaps`, `get_configmap`                                                               |
| CRDs        | `list_api_groups`, `list_api_resources`, `list_custom_resources`, `get_custom_resource`          |

Every tool accepts an optional `context` parameter to target a specific cluster.

## Quick Start

### Claude Desktop (stdio)

```bash
go build -o k8s-mcp-stdio ./cmd/k8s-mcp-stdio
```

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "k8s-mcp": {
      "command": "/absolute/path/to/k8s-mcp-stdio"
    }
  }
}
```

### Docker (HTTP)

```bash
docker compose up --build -d
```

The server listens on `http://localhost:8181/mcp`.

### From Source

```bash
go run .
# Server starts on http://localhost:8080/mcp
```

## Requirements

- Go 1.25+
- A valid kubeconfig (`~/.kube/config` or `KUBECONFIG` env var) with access to your clusters

## Tech Stack

- [mcp-go](https://github.com/mark3labs/mcp-go) — MCP protocol SDK
- [client-go](https://github.com/kubernetes/client-go) — official Kubernetes Go client

## Development

```bash
go build ./...      # build
go vet ./...        # lint
go test ./... -v    # test
```

## License

MIT
