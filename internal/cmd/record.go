package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"tbh/internal/metrics"
)

var (
	recordRunPath string
	recordTokens  int
	recordDuration float64
)

var recordCmd = &cobra.Command{
	Use:   "record",
	Short: "Record metrics for test runs",
	Long: `Record metrics for test runs such as timing data, token usage, and duration.

This command captures timing and token metrics from agent task notifications
and saves them in a standardized JSON format.`,
}

var recordTimingCmd = &cobra.Command{
	Use:   "timing",
	Short: "Record timing metrics for a test run",
	Long: `Record timing metrics for a test run including token usage and execution duration.

Captures timing data immediately when agents complete to ensure metrics are never lost.
Data is saved to timing.json in the specified run directory.

Example:
  tbh record timing --run emoji-removal/iteration-1/test-1/baseline --tokens 15234 --duration 18.4
  tbh record timing --run my-test/iteration-1/case-1/optimized --tokens 9800 --duration 11.8`,
	RunE: runRecordTiming,
}

func init() {
	rootCmd.AddCommand(recordCmd)
	recordCmd.AddCommand(recordTimingCmd)

	recordTimingCmd.Flags().StringVar(&recordRunPath, "run", "",
		"Path to the run directory (required)")
	recordTimingCmd.Flags().IntVar(&recordTokens, "tokens", 0,
		"Total tokens used (required)")
	recordTimingCmd.Flags().Float64Var(&recordDuration, "duration", 0,
		"Total duration in seconds (required)")

	recordTimingCmd.MarkFlagRequired("run")
	recordTimingCmd.MarkFlagRequired("tokens")
	recordTimingCmd.MarkFlagRequired("duration")
}

func runRecordTiming(cmd *cobra.Command, args []string) error {
	fmt.Printf("Recording timing metrics:\n")
	fmt.Printf("  Run: %s\n", recordRunPath)
	fmt.Printf("  Tokens: %d\n", recordTokens)
	fmt.Printf("  Duration: %.2fs\n", recordDuration)

	// Record the timing metrics
	if err := metrics.RecordTiming(recordRunPath, recordTokens, recordDuration); err != nil {
		return err
	}

	fmt.Printf("\n✓ Timing metrics recorded successfully!\n")
	fmt.Printf("  Saved to: %s/timing.json\n", recordRunPath)

	return nil
}
