# Makefile for Power CLI

# Binary name
BINARY_NAME=power
BINARY_WINDOWS=$(BINARY_NAME).exe

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build flags
LDFLAGS=-ldflags "-X main.Version=$(shell git describe --tags --always --dirty 2>/dev/null || echo 'dev')"

# Default target
all: build

# Build the application
build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) .

# Build for Windows
build-windows:
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_WINDOWS) .

# Build for Linux
build-linux:
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) .

# Build for macOS
build-macos:
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) .

# Build for multiple platforms
build-all: build build-windows build-linux build-macos

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME) $(BINARY_WINDOWS)

# Install dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out

# Install the binary to system PATH
install: build
	@if [ "$(OS)" = "Windows_NT" ]; then \
		echo "Installing to Windows System32..."; \
		copy $(BINARY_WINDOWS) C:\Windows\System32\; \
	else \
		echo "Installing to /usr/local/bin..."; \
		sudo cp $(BINARY_NAME) /usr/local/bin/; \
	fi

# Uninstall the binary
uninstall:
	@if [ "$(OS)" = "Windows_NT" ]; then \
		echo "Removing from Windows System32..."; \
		del C:\Windows\System32\$(BINARY_WINDOWS); \
	else \
		echo "Removing from /usr/local/bin..."; \
		sudo rm -f /usr/local/bin/$(BINARY_NAME); \
	fi

# Run the application
run: build
	./$(BINARY_NAME)

# Show help
help:
	@echo "Available targets:"
	@echo "  build         - Build the application for current platform"
	@echo "  build-windows - Build for Windows"
	@echo "  build-linux   - Build for Linux"
	@echo "  build-macos   - Build for macOS"
	@echo "  build-all     - Build for all platforms"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  install       - Install binary to system PATH"
	@echo "  uninstall     - Remove binary from system PATH"
	@echo "  run           - Build and run the application"
	@echo "  help          - Show this help message"

# Development helpers
dev-setup: deps
	@echo "Setting up development environment..."
	@if [ ! -f .git/hooks/pre-commit ]; then \
		echo "Installing git hooks..."; \
		cp scripts/pre-commit .git/hooks/; \
		chmod +x .git/hooks/pre-commit; \
	fi

# Format code
fmt:
	$(GOCMD) fmt ./...

# Vet code
vet:
	$(GOCMD) vet ./...

# Lint code (requires golangci-lint)
lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# Check code quality
check: fmt vet lint test

# Create release archive
release: build-all
	@echo "Creating release archives..."
	@mkdir -p releases
	@tar -czf releases/$(BINARY_NAME)-$(shell uname -s | tr '[:upper:]' '[:lower:]')-$(shell uname -m).tar.gz $(BINARY_NAME)
	@zip -j releases/$(BINARY_NAME)-windows-amd64.zip $(BINARY_WINDOWS)
	@echo "Release archives created in releases/ directory"

.PHONY: all build build-windows build-linux build-macos build-all clean deps test test-coverage install uninstall run help dev-setup fmt vet lint check release
