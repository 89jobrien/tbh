package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"tbh/internal/report"
	"tbh/internal/stats"
)

var (
	benchmarkWorkspace string
	benchmarkOutput    string
)

var benchmarkCmd = &cobra.Command{
	Use:   "benchmark",
	Short: "Aggregate test results into statistical summary",
	Long: `Aggregate test results across all test cases into a statistical summary.

Calculates pass rates, token usage statistics (mean ± stddev), execution time
statistics, and deltas between configurations. Outputs both JSON (machine-readable)
and Markdown (human-readable) formats.

Example:
  tbh benchmark --workspace emoji-removal/iteration-1
  tbh benchmark --workspace my-test/iteration-1 --output results.json`,
	RunE: runBenchmark,
}

func init() {
	rootCmd.AddCommand(benchmarkCmd)

	benchmarkCmd.Flags().StringVar(&benchmarkWorkspace, "workspace", "",
		"Path to the iteration workspace directory (required)")
	benchmarkCmd.Flags().StringVar(&benchmarkOutput, "output", "benchmark.json",
		"Output filename for benchmark results (default: benchmark.json)")

	benchmarkCmd.MarkFlagRequired("workspace")
}

func runBenchmark(cmd *cobra.Command, args []string) error {
	fmt.Printf("Aggregating benchmark results:\n")
	fmt.Printf("  Workspace: %s\n", benchmarkWorkspace)
	fmt.Printf("  Output: %s\n", benchmarkOutput)

	// Aggregate metrics from all test cases
	results, err := stats.AggregateMetrics(benchmarkWorkspace)
	if err != nil {
		return fmt.Errorf("failed to aggregate metrics: %w", err)
	}

	// Determine output path
	outputPath := filepath.Join(benchmarkWorkspace, benchmarkOutput)

	// Write JSON results
	if err := writeBenchmarkJSON(outputPath, results); err != nil {
		return fmt.Errorf("failed to write JSON: %w", err)
	}

	fmt.Printf("\n✓ Benchmark aggregation complete!\n")
	fmt.Printf("  Results saved to: %s\n", outputPath)

	// Also write markdown report
	mdPath := filepath.Join(benchmarkWorkspace, "benchmark.md")
	if err := writeBenchmarkMarkdown(mdPath, results); err != nil {
		return fmt.Errorf("failed to write markdown: %w", err)
	}
	fmt.Printf("  Report saved to: %s\n", mdPath)

	// Print summary
	printBenchmarkSummary(results)

	return nil
}

func writeBenchmarkJSON(path string, results *stats.BenchmarkResults) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func writeBenchmarkMarkdown(path string, results *stats.BenchmarkResults) error {
	markdown := report.GenerateMarkdown(results)
	return os.WriteFile(path, []byte(markdown), 0644)
}

func printBenchmarkSummary(results *stats.BenchmarkResults) {
	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("Test: %s\n", results.TestName)
	fmt.Printf("Configurations: %d\n", len(results.Configurations))

	for _, config := range results.Configurations {
		fmt.Printf("\n%s:\n", config.Name)
		fmt.Printf("  Tokens: %.0f ± %.0f\n", config.Tokens.Mean, config.Tokens.Stddev)
		fmt.Printf("  Time: %.2fs ± %.2fs\n", config.TimeSeconds.Mean, config.TimeSeconds.Stddev)
	}

	if len(results.Deltas) > 0 {
		fmt.Printf("\nDeltas vs %s:\n", results.Configurations[0].Name)
		for i := 0; i < len(results.Deltas); i += 2 {
			if i+1 < len(results.Deltas) {
				tokenDelta := results.Deltas[i]
				timeDelta := results.Deltas[i+1]
				configIdx := (i / 2) + 1
				if configIdx < len(results.Configurations) {
					fmt.Printf("\n%s:\n", results.Configurations[configIdx].Name)
					fmt.Printf("  Tokens: %+.0f (%+.1f%%)\n", tokenDelta.AbsoluteDelta, tokenDelta.PercentageChange)
					fmt.Printf("  Time: %+.2fs (%+.1f%%)\n", timeDelta.AbsoluteDelta, timeDelta.PercentageChange)
				}
			}
		}
	}
}
