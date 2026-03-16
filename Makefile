.PHONY: build test clean install lint

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "v0.1.0")
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

build:
	CGO_ENABLED=1 go build $(LDFLAGS) -o bin/llmguard ./cmd/llmguard

install:
	CGO_ENABLED=1 go install $(LDFLAGS) ./cmd/llmguard

test:
	go test -v ./...

test-cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run

clean:
	rm -rf bin/ dist/ coverage.out coverage.html

release: clean
	mkdir -p dist
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 go build $(LDFLAGS) -o dist/llmguard-darwin-arm64 ./cmd/llmguard
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 go build $(LDFLAGS) -o dist/llmguard-darwin-amd64 ./cmd/llmguard
	GOOS=linux GOARCH=amd64 CGO_ENABLED=1 go build $(LDFLAGS) -o dist/llmguard-linux-amd64 ./cmd/llmguard

docker:
	docker build -t llmguard:$(VERSION) .

run-scan:
	go run ./cmd/llmguard scan ./examples/vulnerable-chatbot --verbose

help:
	@echo "Available targets:"
	@echo "  build      - Build the llmguard binary"
	@echo "  install    - Install llmguard to GOPATH/bin"
	@echo "  test       - Run tests"
	@echo "  test-cover - Run tests with coverage"
	@echo "  lint       - Run linter"
	@echo "  clean      - Clean build artifacts"
	@echo "  release    - Build release binaries"
	@echo "  docker     - Build Docker image"
	@echo "  help       - Show this help"
