# tbh - Test Bench CLI
# Quick commands for development and testing

# Default recipe (shows available commands)
default:
    @just --list

# Build the tbh binary
build:
    @echo "Building tbh..."
    go build -o tbh ./cmd/tbh
    @echo "✓ Build complete: ./tbh"

# Build and install to $GOPATH/bin
install:
    @echo "Installing tbh..."
    go install ./cmd/tbh
    @echo "✓ Installed to $(go env GOPATH)/bin/tbh"

# Run tests
test:
    @echo "Running tests..."
    go test -v ./...

# Run tests with coverage
test-coverage:
    @echo "Running tests with coverage..."
    go test -v -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html
    @echo "✓ Coverage report: coverage.html"

# Clean build artifacts and test workspaces
clean:
    @echo "Cleaning build artifacts..."
    rm -f tbh
    rm -f testbench
    rm -f coverage.out coverage.html
    rm -rf test-workspace demo-test demo-workspace
    @echo "✓ Clean complete"

# Format code
fmt:
    @echo "Formatting code..."
    go fmt ./...
    @echo "✓ Format complete"

# Run linter
lint:
    @echo "Running linter..."
    go vet ./...
    @echo "✓ Lint complete"

# Tidy dependencies
tidy:
    @echo "Tidying dependencies..."
    go mod tidy
    @echo "✓ Dependencies tidied"

# Full check (format, lint, test)
check: fmt lint test

# Create a demo workspace for testing
demo-setup:
    @echo "Setting up demo workspace..."
    ./tbh init demo-workspace --configs baseline,optimized,experimental
    @echo "Creating test case directories..."
    mkdir -p demo-workspace/iteration-1/test-case-1/{baseline,optimized,experimental}/outputs
    mkdir -p demo-workspace/iteration-1/test-case-2/{baseline,optimized,experimental}/outputs
    @echo "✓ Demo workspace created: demo-workspace/"

# Run interactive demo
demo: clean build demo-setup
    @echo ""
    @echo "========================================"
    @echo "  TBH Interactive Demo"
    @echo "========================================"
    @echo ""
    @echo "Demo workspace created with:"
    @echo "  - 3 configurations: baseline, optimized, experimental"
    @echo "  - 2 test cases ready for data"
    @echo ""
    @echo "Recording sample metrics..."
    @echo ""
    # Test case 1 - baseline
    ./tbh record timing --run demo-workspace/iteration-1/test-case-1/baseline --tokens 15234 --duration 18.4
    # Test case 1 - optimized
    ./tbh record timing --run demo-workspace/iteration-1/test-case-1/optimized --tokens 12180 --duration 14.2
    # Test case 1 - experimental
    ./tbh record timing --run demo-workspace/iteration-1/test-case-1/experimental --tokens 9800 --duration 11.8
    @echo ""
    # Test case 2 - baseline
    ./tbh record timing --run demo-workspace/iteration-1/test-case-2/baseline --tokens 14890 --duration 17.9
    # Test case 2 - optimized
    ./tbh record timing --run demo-workspace/iteration-1/test-case-2/optimized --tokens 11950 --duration 13.8
    # Test case 2 - experimental
    ./tbh record timing --run demo-workspace/iteration-1/test-case-2/experimental --tokens 9450 --duration 11.2
    @echo ""
    @echo "✓ Sample metrics recorded!"
    @echo ""
    @echo "Demo workspace structure:"
    @tree -L 4 demo-workspace
    @echo ""
    @echo "Next steps:"
    @echo "  1. Try interactive mode: ./tbh record timing"
    @echo "  2. Generate benchmark: ./tbh benchmark --workspace demo-workspace/iteration-1"
    @echo "  3. View results: cat demo-workspace/iteration-1/benchmark.md"
    @echo ""

# Run interactive init demo
demo-init: build
    @echo ""
    @echo "========================================"
    @echo "  Interactive Init Demo"
    @echo "========================================"
    @echo ""
    @echo "This will guide you through creating a workspace interactively."
    @echo "Press Ctrl+C to cancel at any time."
    @echo ""
    ./tbh init

# Run interactive record demo (requires existing workspace)
demo-record: build
    @echo ""
    @echo "========================================"
    @echo "  Interactive Record Demo"
    @echo "========================================"
    @echo ""
    @echo "This will guide you through recording metrics interactively."
    @echo "Press Ctrl+C to cancel at any time."
    @echo ""
    ./tbh record timing

# Show version
version: build
    ./tbh --version

# Show help
help: build
    ./tbh --help

# Quick rebuild and test
quick: build
    @echo "✓ Quick build complete"
    @./tbh --version

# Development watch (requires entr: brew install entr)
watch:
    @echo "Watching for changes... (press Ctrl+C to stop)"
    @find . -name '*.go' | entr -c just quick

# Initialize git hooks
git-hooks:
    @echo "Setting up git hooks..."
    @echo '#!/bin/bash\njust fmt lint' > .git/hooks/pre-commit
    @chmod +x .git/hooks/pre-commit
    @echo "✓ Pre-commit hook installed"

# Show project structure
tree:
    @tree -I '.git|.claude|.ctx|test-workspace|demo-workspace|demo-test' -L 3

# Run all checks before commit
pre-commit: fmt lint test build
    @echo "✓ All pre-commit checks passed!"

# Release build (optimized binary)
release:
    @echo "Building release binary..."
    go build -ldflags="-s -w" -o tbh ./cmd/tbh
    @echo "✓ Release build complete: ./tbh"
    @ls -lh tbh

# Show dependencies
deps:
    @echo "Dependencies:"
    @go list -m all

# Benchmark the CLI performance
bench:
    @echo "Benchmarking init command..."
    @time ./tbh init bench-test --configs baseline,treatment 2>/dev/null
    @rm -rf bench-test
    @echo "✓ Benchmark complete"
