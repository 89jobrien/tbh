# tbh

A command-line tool for running parallel agent experiments with automatic metric collection and statistical
analysis.

## Overview

tbh enables developers to objectively compare different approaches, configurations, or implementations by
running controlled experiments and collecting quantitative evidence about performance, quality, and cost.

## Features

- **Workspace Management**: Structured organization for experiment results
- **Automatic Metric Collection**: Capture timing and token data from agent task notifications
- **Statistical Analysis**: Mean, standard deviation, and delta calculations
- **Comparison Reports**: Human-readable markdown reports with clear recommendations
- **Programmatic Grading**: Evaluate outputs against custom assertions

## Installation

```bash
go install ./cmd/tbh
```

Or download pre-built binaries from the releases page.

## Quick Start

### Interactive Mode (Recommended)

```bash
# 1. Initialize workspace (interactive prompts)
tbh init

# 2. Run your experiments (spawn agents manually)
# ... agents run ...

# 3. Record metrics (interactive selection)
tbh record timing

# 4. Generate benchmark
tbh benchmark --workspace my-test/iteration-1

# 5. View report
cat my-test/iteration-1/benchmark.md
```

### Non-Interactive Mode

```bash
# 1. Initialize workspace with flags
tbh init my-test --configs baseline,optimized

# 2. Run your experiments
# ... agents run ...

# 3. Record metrics with flags
tbh record timing --run my-test/iteration-1/case-1/baseline --tokens 12500 --duration 15.2
tbh record timing --run my-test/iteration-1/case-1/optimized --tokens 9800 --duration 11.8

# 4. Generate benchmark
tbh benchmark --workspace my-test/iteration-1

# 5. View report
cat my-test/iteration-1/benchmark.md
```

## Usage

### Interactive Mode

tbh supports interactive mode for a user-friendly experience:

**Initialize Workspace Interactively:**
```bash
tbh init
# or
tbh init -i
```

You'll be prompted for:
- Test workspace name
- Configuration names (add as many as you want, minimum 2)

**Record Metrics Interactively:**
```bash
tbh record timing
# or
tbh record timing -i
```

You'll be prompted to:
- Select workspace from available workspaces
- Select iteration
- Select test case
- Select configuration
- Enter token count
- Enter duration in seconds

### Non-Interactive Mode

### Initialize Workspace

```bash
tbh init <test-name> --configs baseline,treatment
```

Creates a standardized directory structure for organizing experiment results.

### Record Metrics

```bash
tbh record timing --run <path> --tokens <count> --duration <seconds>
```

Captures timing data immediately when agents complete.

### Generate Benchmark

```bash
tbh benchmark --workspace <path>
```

Aggregates results across test cases into statistical summary.

### Generate Report

```bash
tbh report --benchmark <path>
```

Creates human-readable markdown report with recommendations.

## Development

### Using Just (Recommended)

This project includes a [justfile](https://github.com/casey/just) for common development tasks.

**Quick Start:**
```bash
# Install just: brew install just (macOS) or cargo install just

# Show all available commands
just

# Build the project
just build

# Run the interactive demo
just demo

# Run all checks (format, lint, test)
just check

# Quick build and version check
just quick
```

**Common Commands:**
```bash
just build          # Build the tbh binary
just test           # Run tests
just test-coverage  # Run tests with coverage report
just clean          # Clean build artifacts and test workspaces
just fmt            # Format code
just lint           # Run linter
just install        # Install to $GOPATH/bin

just demo           # Full interactive demo with sample data
just demo-init      # Try interactive workspace creation
just demo-record    # Try interactive metric recording

just tree           # Show project structure
just pre-commit     # Run all checks before committing
```

### Manual Commands

If you prefer not to use just:

```bash
# Build
go build -o tbh ./cmd/tbh

# Run tests
go test ./...

# Install locally
go install ./cmd/tbh
```

## Project Structure

```text
tbh/
├── cmd/
│   └── tbh/          # Main entry point
├── internal/
│   ├── cmd/                # Cobra commands
│   ├── workspace/          # Workspace management
│   ├── metrics/            # Metric collection
│   ├── stats/              # Statistical calculations
│   └── report/             # Report generation
└── README.md
```

## License

MIT
