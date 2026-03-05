package cmd

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"tbh/internal/metrics"
	"tbh/internal/workspace"
)

var (
	recordRunPath     string
	recordTokens      int
	recordDuration    float64
	recordInteractive bool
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
  tbh record timing --run my-test/iteration-1/case-1/optimized --tokens 9800 --duration 11.8
  tbh record timing  # Interactive mode`,
	RunE: runRecordTiming,
}

func init() {
	rootCmd.AddCommand(recordCmd)
	recordCmd.AddCommand(recordTimingCmd)

	recordTimingCmd.Flags().StringVar(&recordRunPath, "run", "",
		"Path to the run directory")
	recordTimingCmd.Flags().IntVar(&recordTokens, "tokens", 0,
		"Total tokens used")
	recordTimingCmd.Flags().Float64Var(&recordDuration, "duration", 0,
		"Total duration in seconds")
	recordTimingCmd.Flags().BoolVarP(&recordInteractive, "interactive", "i", false,
		"Force interactive mode")
}

func runRecordTiming(cmd *cobra.Command, args []string) error {
	var runPath string
	var tokens int
	var duration float64

	// Determine if we should use interactive mode
	interactive := recordInteractive || recordRunPath == ""

	if interactive {
		// Scan for available workspaces
		workspaces, err := workspace.ScanWorkspaces()
		if err != nil {
			return fmt.Errorf("failed to scan workspaces: %w", err)
		}

		if len(workspaces) == 0 {
			return fmt.Errorf("no workspaces found. Create one with: tbh init")
		}

		// Select workspace
		var selectedWorkspace string
		prompt := &survey.Select{
			Message: "Select workspace:",
			Options: workspaces,
		}
		if err := survey.AskOne(prompt, &selectedWorkspace); err != nil {
			return err
		}

		// Scan for iterations
		iterations, err := workspace.ScanIterations(selectedWorkspace)
		if err != nil {
			return fmt.Errorf("failed to scan iterations: %w", err)
		}

		if len(iterations) == 0 {
			return fmt.Errorf("no iterations found in workspace %s", selectedWorkspace)
		}

		// Select iteration
		var selectedIteration string
		prompt = &survey.Select{
			Message: "Select iteration:",
			Options: iterations,
		}
		if err := survey.AskOne(prompt, &selectedIteration); err != nil {
			return err
		}

		// Scan for test cases
		testCases, err := workspace.ScanTestCases(selectedWorkspace, selectedIteration)
		if err != nil {
			return fmt.Errorf("failed to scan test cases: %w", err)
		}

		if len(testCases) == 0 {
			return fmt.Errorf("no test cases found. Create one with: mkdir -p %s/%s/test-case-1",
				selectedWorkspace, selectedIteration)
		}

		// Select test case
		var selectedTestCase string
		prompt = &survey.Select{
			Message: "Select test case:",
			Options: testCases,
		}
		if err := survey.AskOne(prompt, &selectedTestCase); err != nil {
			return err
		}

		// Scan for configurations
		configs, err := workspace.ScanConfigurations(selectedWorkspace, selectedIteration, selectedTestCase)
		if err != nil {
			return fmt.Errorf("failed to scan configurations: %w", err)
		}

		if len(configs) == 0 {
			return fmt.Errorf("no configurations found. Create them based on your workspace setup")
		}

		// Select configuration
		var selectedConfig string
		prompt = &survey.Select{
			Message: "Select configuration:",
			Options: configs,
		}
		if err := survey.AskOne(prompt, &selectedConfig); err != nil {
			return err
		}

		// Build run path
		runPath = filepath.Join(selectedWorkspace, selectedIteration, selectedTestCase, selectedConfig)

		// Prompt for tokens
		var tokensStr string
		tokensPrompt := &survey.Input{
			Message: "Total tokens used:",
			Help:    "Enter the total number of tokens consumed by the agent",
		}
		if err := survey.AskOne(tokensPrompt, &tokensStr, survey.WithValidator(survey.Required)); err != nil {
			return err
		}

		tokens, err = strconv.Atoi(tokensStr)
		if err != nil || tokens < 0 {
			return fmt.Errorf("invalid tokens value: must be a non-negative integer")
		}

		// Prompt for duration
		var durationStr string
		durationPrompt := &survey.Input{
			Message: "Duration in seconds:",
			Help:    "Enter the total execution time in seconds (e.g., 18.4)",
		}
		if err := survey.AskOne(durationPrompt, &durationStr, survey.WithValidator(survey.Required)); err != nil {
			return err
		}

		duration, err = strconv.ParseFloat(durationStr, 64)
		if err != nil || duration < 0 {
			return fmt.Errorf("invalid duration value: must be a non-negative number")
		}
	} else {
		// Non-interactive mode
		runPath = recordRunPath
		tokens = recordTokens
		duration = recordDuration
	}

	fmt.Printf("\nRecording timing metrics:\n")
	fmt.Printf("  Run: %s\n", runPath)
	fmt.Printf("  Tokens: %d\n", tokens)
	fmt.Printf("  Duration: %.2fs\n", duration)

	// Record the timing metrics
	if err := metrics.RecordTiming(runPath, tokens, duration); err != nil {
		return err
	}

	fmt.Printf("\n✓ Timing metrics recorded successfully!\n")
	fmt.Printf("  Saved to: %s/timing.json\n", runPath)

	return nil
}
