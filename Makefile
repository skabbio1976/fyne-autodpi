# Makefile for fyne-autodpi

.PHONY: test bench example-basic example-advanced example-detect clean help

# Default target
all: test

# Run tests
test:
	@echo "Running tests..."
	go test -v

# Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem

# Build all examples
examples: example-basic example-advanced example-detect

# Build basic example
example-basic:
	@echo "Building basic example..."
	cd examples/basic && go build -o basic main.go

# Build advanced example
example-advanced:
	@echo "Building advanced example..."
	cd examples/advanced && go build -o advanced main.go

# Build detect-only example
example-detect:
	@echo "Building detect-only example..."
	cd examples/detect-only && go build -o detect-only main.go

# Run basic example
run-basic: example-basic
	@echo "Running basic example..."
	cd examples/basic && ./basic

# Run advanced example
run-advanced: example-advanced
	@echo "Running advanced example..."
	cd examples/advanced && ./advanced

# Run detect-only example
run-detect: example-detect
	@echo "Running detect-only example..."
	cd examples/detect-only && ./detect-only

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f coverage.out coverage.html
	rm -f examples/basic/basic
	rm -f examples/advanced/advanced
	rm -f examples/detect-only/detect-only
	go clean

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run || echo "golangci-lint not installed, run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"

# Tidy dependencies
tidy:
	@echo "Tidying dependencies..."
	go mod tidy

# Show help
help:
	@echo "Available targets:"
	@echo "  make test           - Run unit tests"
	@echo "  make coverage       - Run tests with coverage report"
	@echo "  make bench          - Run benchmarks"
	@echo "  make examples       - Build all examples"
	@echo "  make example-basic  - Build basic example"
	@echo "  make example-advanced - Build advanced example"
	@echo "  make example-detect - Build detect-only example"
	@echo "  make run-basic      - Build and run basic example"
	@echo "  make run-advanced   - Build and run advanced example"
	@echo "  make run-detect     - Build and run detect-only example"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make fmt            - Format code"
	@echo "  make lint           - Run linter"
	@echo "  make tidy           - Tidy dependencies"
	@echo "  make help           - Show this help message"
