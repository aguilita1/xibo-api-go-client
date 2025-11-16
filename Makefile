.PHONY: build test clean lint fmt vet deps example help

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOTESTSUM=gotestsum
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOVET=$(GOCMD) vet
GOCOVER=$(GOCMD) tool cover
GOLIST=$(GOCMD) list

# Directories
BUILD_DIR=build
BINARY_DIR=$(BUILD_DIR)/bin
BINARY_LINUX_DIR=$(BUILD_DIR)/bin/linux

# Exclude directories from test/coverage ===
EXCLUDE_DIRS := examples
PKGS := $(shell $(GOLIST) ./... | grep -v -E "$(EXCLUDE_DIRS)")

# Build the project
build:
	$(GOBUILD) -o $(BINARY_DIR) -v ./examples/basic_usage.go

# Build for Linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_LINUX_DIR) -v ./examples/basic_usage.go

# Run tests
test:
	mkdir -p $(BUILD_DIR) && \
	$(GOTESTSUM) --format short-verbose && \
	$(GOTESTSUM) -- $(PKGS) -coverprofile=$(BUILD_DIR)/coverage.out -covermode=atomic && \
	$(GOCOVER) -html=$(BUILD_DIR)/coverage.out -o $(BUILD_DIR)/coverage.html

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Format code
fmt:
	$(GOFMT) -s -w .

# Run go vet
vet:
	$(GOVET) ./...

# Run linter (requires golangci-lint to be installed)
lint:
	golangci-lint run

# Install golangci-lint
install-lint:
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin v1.54.2

# Run the basic usage example
example:
	$(GOCMD) run examples/basic_usage.go

# Run all checks (format, vet, lint, test)
check: fmt vet lint test

# Initialize the project (download deps, format, test)
init: deps fmt test

# Show help
help:
	@echo "Available targets:"
	@echo "  build         - Build the example binary"
	@echo "  build-linux   - Build the example binary for Linux"
	@echo "  test          - Run tests with coverage report"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  fmt           - Format code"
	@echo "  vet           - Run go vet"
	@echo "  lint          - Run golangci-lint"
	@echo "  install-lint  - Install golangci-lint"
	@echo "  example       - Run the basic usage example"
	@echo "  check         - Run all checks (fmt, vet, lint, test)"
	@echo "  init          - Initialize project (deps, fmt, test)"
	@echo "  help          - Show this help message"

# Default target
all: check build
