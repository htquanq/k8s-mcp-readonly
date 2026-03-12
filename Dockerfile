# Build stage
FROM golang:1.24-alpine AS builder

ENV GOTOOLCHAIN=auto

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o k8s-mcp ./cmd/k8s-mcp

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/k8s-mcp /usr/local/bin/k8s-mcp

EXPOSE 8080

ENTRYPOINT ["k8s-mcp"]
