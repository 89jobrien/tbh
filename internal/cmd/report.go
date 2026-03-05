package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"tbh/internal/report"
	"tbh/internal/stats"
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

	// Read benchmark JSON
	data, err := os.ReadFile(reportBenchmark)
	if err != nil {
		return fmt.Errorf("failed to read benchmark file: %w", err)
	}

	var results stats.BenchmarkResults
	if err := json.Unmarshal(data, &results); err != nil {
		return fmt.Errorf("failed to parse benchmark JSON: %w", err)
	}

	// Generate markdown report
	markdown := report.GenerateMarkdown(&results)

	// Write to output file
	if err := os.WriteFile(reportOutput, []byte(markdown), 0644); err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	fmt.Printf("\n✓ Report generated successfully!\n")
	fmt.Printf("  Saved to: %s\n", reportOutput)

	return nil
}
