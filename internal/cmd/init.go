package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"tbh/internal/workspace"
)

var (
	initConfigs []string
)

var initCmd = &cobra.Command{
	Use:   "init <test-name>",
	Short: "Initialize a new test workspace",
	Long: `Initialize a new test workspace with the specified configurations.

Creates a standardized directory structure for organizing experiment results.
Each configuration gets an isolated directory for outputs, timing data, and grading results.

Example:
  tbh init emoji-removal --configs baseline,treatment
  tbh init my-test --configs baseline,optimized,experimental`,
	Args: cobra.ExactArgs(1),
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().StringSliceVar(&initConfigs, "configs", []string{"baseline", "treatment"},
		"Comma-separated list of configuration names (default: baseline,treatment)")
}

func runInit(cmd *cobra.Command, args []string) error {
	testName := args[0]

	if len(initConfigs) < 2 {
		return fmt.Errorf("at least 2 configurations are required, got %d", len(initConfigs))
	}

	fmt.Printf("Initializing workspace: %s\n", testName)
	fmt.Printf("Configurations: %v\n", initConfigs)

	// Create workspace configuration
	config := workspace.WorkspaceConfig{
		TestName:       testName,
		Configurations: initConfigs,
	}

	// Initialize the workspace
	if err := workspace.Initialize(config); err != nil {
		return err
	}

	fmt.Printf("\n✓ Workspace created successfully!\n")
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("1. Create test case directories:\n")
	fmt.Printf("   cd %s/iteration-1\n", testName)
	fmt.Printf("   mkdir -p test-case-1/{%s}/outputs\n", formatConfigsForBash(initConfigs))
	fmt.Printf("\n2. Run your experiments\n")
	fmt.Printf("\n3. Record metrics as agents complete:\n")
	fmt.Printf("   tbh record timing --run %s/iteration-1/test-case-1/<config> --tokens X --duration Y\n", testName)
	fmt.Printf("\n4. Generate benchmark:\n")
	fmt.Printf("   tbh benchmark --workspace %s/iteration-1\n", testName)
	fmt.Printf("\nSee %s/README.md for detailed instructions.\n", testName)

	return nil
}

func formatConfigsForBash(configs []string) string {
	if len(configs) == 0 {
		return ""
	}
	if len(configs) == 1 {
		return configs[0]
	}

	result := ""
	for i, cfg := range configs {
		if i > 0 {
			result += ","
		}
		result += cfg
	}
	return result
}
