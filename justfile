# tbh - Quick commands

# Show available commands
default:
    @just --list

# Build the binary
build:
    go build -o tbh ./cmd/tbh

# Run tests
test:
    go test -v ./...

# Clean build artifacts and test workspaces
clean:
    rm -f tbh coverage.out
    rm -rf demo-workspace test-workspace

# Run full demo with sample data
demo: clean build
    @echo "Creating demo workspace..."
    ./tbh init demo-workspace --configs baseline,optimized,experimental
    mkdir -p demo-workspace/iteration-1/test-case-{1,2}/{baseline,optimized,experimental}/outputs
    @echo "\nRecording sample metrics..."
    ./tbh record timing --run demo-workspace/iteration-1/test-case-1/baseline --tokens 15234 --duration 18.4
    ./tbh record timing --run demo-workspace/iteration-1/test-case-1/optimized --tokens 12180 --duration 14.2
    ./tbh record timing --run demo-workspace/iteration-1/test-case-1/experimental --tokens 9800 --duration 11.8
    ./tbh record timing --run demo-workspace/iteration-1/test-case-2/baseline --tokens 14890 --duration 17.9
    ./tbh record timing --run demo-workspace/iteration-1/test-case-2/optimized --tokens 11950 --duration 13.8
    ./tbh record timing --run demo-workspace/iteration-1/test-case-2/experimental --tokens 9450 --duration 11.2
    @echo "\n✓ Metrics recorded! Running benchmark aggregation..."
    ./tbh benchmark --workspace demo-workspace/iteration-1
    @echo "\n✓ Demo complete! Workspace structure:"
    @tree -L 4 demo-workspace 2>/dev/null || find demo-workspace -type f -name "*.json"
    @echo "\nGenerated files:"
    @echo "  - demo-workspace/iteration-1/benchmark.json (machine-readable)"
    @echo "  - demo-workspace/iteration-1/benchmark.md (human-readable)"
    @echo "\nView the report: cat demo-workspace/iteration-1/benchmark.md"
