package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	reportBenchmark string
	reportOutput    string
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate human-readable markdown report from benchmark results",
	Long: `Generate a human-readable markdown report from benchmark results.

Creates a comprehensive report with summary statistics tables, per-test-case
breakdowns, highlighted significant differences, and interpretation guidance.

Example:
  tbh report --benchmark emoji-removal/iteration-1/benchmark.json
  tbh report --benchmark my-test/iteration-1/benchmark.json --output report.md`,
	RunE: runReport,
}

func init() {
	rootCmd.AddCommand(reportCmd)

	reportCmd.Flags().StringVar(&reportBenchmark, "benchmark", "",
		"Path to benchmark.json file (required)")
	reportCmd.Flags().StringVar(&reportOutput, "output", "report.md",
		"Output filename for the report (default: report.md)")

	reportCmd.MarkFlagRequired("benchmark")
}

func runReport(cmd *cobra.Command, args []string) error {
	fmt.Printf("Generating report:\n")
	fmt.Printf("  Benchmark: %s\n", reportBenchmark)
	fmt.Printf("  Output: %s\n", reportOutput)

	// TODO: Implement report generation
	// - Read benchmark.json
	// - Generate markdown with:
	//   - Summary section
	//   - Results tables
	//   - Per-test-case breakdown
	//   - Recommendations based on deltas
	// - Write to output file

	return fmt.Errorf("not yet implemented")
}
