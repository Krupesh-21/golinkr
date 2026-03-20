.PHONY: help build run test clean fmt lint install-tools dev

# Variables
BINARY_NAME=golinkr
GO=go
GOFLAGS=-v
PORT=8080

help:
    @echo "Available targets:"
    @echo "  make build          - Build the binary"
    @echo "  make run            - Run the application"
    @echo "  make dev            - Run with hot reload (requires air)"
    @echo "  make test           - Run tests"
    @echo "  make test-coverage  - Run tests with coverage report"
    @echo "  make fmt            - Format code"
    @echo "  make lint           - Run linter (requires golangci-lint)"
    @echo "  make clean          - Clean build artifacts"
    @echo "  make install-tools  - Install development tools"

build:
    @echo "Building $(BINARY_NAME)..."
    $(GO) build $(GOFLAGS) -o bin/$(BINARY_NAME) ./cmd/server

run: build
    @echo "Running $(BINARY_NAME)..."
    ./bin/$(BINARY_NAME)

dev:
    @echo "Running with hot reload..."
    @which air > /dev/null || (echo "air not found. Install with: go install github.com/cosmtrek/air@latest" && exit 1)
    air

test:
    @echo "Running tests..."
    $(GO) test $(GOFLAGS) -race ./...

test-coverage:
    @echo "Running tests with coverage..."
    $(GO) test -race -coverprofile=coverage.out ./...
    $(GO) tool cover -html=coverage.out -o coverage.html
    @echo "Coverage report generated: coverage.html"

fmt:
    @echo "Formatting code..."
    $(GO) fmt ./...

lint:
    @echo "Running linter..."
    @which golangci-lint > /dev/null || (echo "golangci-lint not found. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
    golangci-lint run ./...

clean:
    @echo "Cleaning..."
    $(GO) clean
    rm -f bin/$(BINARY_NAME)
    rm -f coverage.out coverage.html

install-tools:
    @echo "Installing development tools..."
    $(GO) install github.com/cosmtrek/air@latest
    $(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

deps:
    @echo "Downloading dependencies..."
    $(GO) mod download
    $(GO) mod tidy

.PHONY: help build run dev test test-coverage fmt lint clean install-tools deps