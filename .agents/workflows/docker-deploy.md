---
description: How to build and deploy the k8s-mcp server using Docker (HTTP transport). Use when deploying or testing the containerized server.
---

# Docker Deployment Workflow

## 1. Build and start the container

```bash
docker compose up --build -d
```

## 2. Verify the server is running

// turbo
```bash
curl -s -X POST http://localhost:8181/mcp -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"2024-11-05\",\"capabilities\":{},\"clientInfo\":{\"name\":\"test\",\"version\":\"1.0\"}}}"
```

## 3. View logs

// turbo
```bash
docker compose logs -f
```

## 4. Stop the server

```bash
docker compose down
```

## Notes

- The Docker image uses a multi-stage build: `golang:1.25` → `alpine:3.20`
- Server listens on `http://localhost:8181/mcp`
- Kubeconfig is mounted into the container via `docker-compose.yml`
