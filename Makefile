# ================================
# Go SDK Makefile
# ================================

.PHONY: all build test clean proto-buf proto-protoc proto-install proto-clean install lint fmt help

# Variables
GO=go
PROTO_DIR=proto

# ================================
# Build Commands
# ================================

all: test

build:
	@echo "Building SDK packages..."
	$(GO) build ./...

install:
	@echo "Installing SDK..."
	$(GO) install ./...

clean:
	@echo "Cleaning..."
	$(GO) clean
	rm -rf coverage.out coverage.html

# ================================
# Test Commands
# ================================

test:
	@echo "Running tests..."
	$(GO) test -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-race:
	@echo "Running tests with race detector..."
	$(GO) test -race -v ./...

test-bench:
	@echo "Running benchmarks..."
	$(GO) test -bench=. -benchmem ./...

# ================================
# Protobuf Commands
# ================================

# Generate protobuf files with buf (recommended)
proto-buf:
	@echo "Generating protobuf files with buf..."
	@if [ -d "$(PROTO_DIR)" ]; then \
		cd $(PROTO_DIR) && buf generate; \
	else \
		echo "No proto directory found, skipping..."; \
	fi

# Generate protobuf files with protoc (alternative)
proto-protoc:
	@echo "Generating protobuf files with protoc..."
	@if ! command -v protoc >/dev/null 2>&1; then \
		echo "Error: protoc is not installed. Run 'make proto-install' first."; \
		exit 1; \
	fi
	@if [ -d "$(PROTO_DIR)" ]; then \
		protoc --go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative \
			$(PROTO_DIR)/**/*.proto; \
	else \
		echo "No proto directory found, skipping..."; \
	fi

# Install protobuf tools
proto-install:
	@echo "Installing protobuf tools..."
	$(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	$(GO) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	$(GO) install github.com/bufbuild/buf/cmd/buf@latest
	@echo "✓ Protobuf tools installed"
	@echo "Note: You may also need to install protoc separately:"
	@echo "  - macOS: brew install protobuf"
	@echo "  - Linux: apt-get install protobuf-compiler"
	@echo "  - Windows: choco install protoc"

# Clean generated protobuf files
proto-clean:
	@echo "Cleaning generated protobuf files..."
	@if [ -d "$(PROTO_DIR)" ]; then \
		find $(PROTO_DIR) -name "*.pb.go" -type f -delete; \
		echo "✓ Cleaned"; \
	else \
		echo "No proto directory found, skipping..."; \
	fi

# ================================
# Development Commands
# ================================

# Install development tools
tools:
	$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GO) install golang.org/x/tools/cmd/goimports@latest

lint:
	@echo "Running linter..."
	golangci-lint run ./...

fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...
	goimports -w .

# Update dependencies
deps:
	@echo "Updating dependencies..."
	$(GO) get -u ./...
	$(GO) mod tidy

# Verify dependencies
verify:
	@echo "Verifying dependencies..."
	$(GO) mod verify

# ================================
# Documentation
# ================================

docs:
	@echo "Generating Go documentation..."
	godoc -http=:6060
	@echo "Documentation available at http://localhost:6060/pkg/github.com/minisource/go-sdk/"

# ================================
# Release Commands
# ================================

# Tag a new version
# Usage: make tag version=v0.1.0
tag:
	@if [ -z "$(version)" ]; then \
		echo "Error: Please provide version: make tag version=v0.1.0"; \
		exit 1; \
	fi
	@echo "Creating tag $(version)..."
	git tag -a $(version) -m "Release $(version)"
	git push origin $(version)
	@echo "✓ Tag $(version) created and pushed"

# ================================
# Help
# ================================

help:
	@echo "Go SDK Makefile Commands"
	@echo ""
	@echo "Build:"
	@echo "  make build          - Build all SDK packages"
	@echo "  make install        - Install SDK locally"
	@echo "  make clean          - Clean build artifacts"
	@echo ""
	@echo "Test:"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage report"
	@echo "  make test-race      - Run tests with race detector"
	@echo "  make test-bench     - Run benchmarks"
	@echo ""
	@echo "Protobuf:"
	@echo "  make proto-buf      - Generate protobuf files with buf"
	@echo "  make proto-protoc   - Generate protobuf files with protoc"
	@echo "  make proto-install  - Install protobuf generation tools"
	@echo "  make proto-clean    - Remove generated protobuf files"
	@echo ""
	@echo "Development:"
	@echo "  make tools          - Install development tools"
	@echo "  make lint           - Run linter"
	@echo "  make fmt            - Format code"
	@echo "  make deps           - Update dependencies"
	@echo "  make verify         - Verify dependencies"
	@echo ""
	@echo "Documentation:"
	@echo "  make docs           - Start godoc server"
	@echo ""
	@echo "Release:"
	@echo "  make tag version=vX.Y.Z - Create and push a new tag"
