VERSION ?= $(shell git describe --tags --always --dirty)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: build test vet lint docker clean

build:
	go build -ldflags "$(LDFLAGS)" -o k8s-mcp ./cmd/k8s-mcp
	go build -ldflags "$(LDFLAGS)" -o k8s-mcp-stdio ./cmd/k8s-mcp-stdio

test:
	go test ./... -v -count=1

vet:
	go vet ./...

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found, skipping lint"; \
	fi

docker:
	VERSION=$(VERSION) docker compose build
	VERSION=$(VERSION) docker compose up -d

clean:
	rm -f k8s-mcp k8s-mcp-stdio
