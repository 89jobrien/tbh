package cmd

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"tbh/internal/workspace"
)

var (
	initConfigs     []string
	initInteractive bool
)

var initCmd = &cobra.Command{
	Use:   "init [test-name]",
	Short: "Initialize a new test workspace",
	Long: `Initialize a new test workspace with the specified configurations.

Creates a standardized directory structure for organizing experiment results.
Each configuration gets an isolated directory for outputs, timing data, and grading results.

Example:
  tbh init emoji-removal --configs baseline,treatment
  tbh init my-test --configs baseline,optimized,experimental
  tbh init  # Interactive mode`,
	Args: cobra.MaximumNArgs(1),
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().StringSliceVar(&initConfigs, "configs", nil,
		"Comma-separated list of configuration names")
	initCmd.Flags().BoolVarP(&initInteractive, "interactive", "i", false,
		"Force interactive mode")
}

func runInit(cmd *cobra.Command, args []string) error {
	var testName string
	var configs []string

	// Determine if we should use interactive mode
	interactive := initInteractive || len(args) == 0 || initConfigs == nil

	if interactive {
		// Interactive mode: prompt for test name
		if len(args) == 0 {
			prompt := &survey.Input{
				Message: "Test name:",
				Help:    "Enter a name for your test workspace (e.g., emoji-removal, api-optimization)",
			}
			if err := survey.AskOne(prompt, &testName, survey.WithValidator(survey.Required)); err != nil {
				return err
			}
		} else {
			testName = args[0]
		}

		// Interactive mode: prompt for configurations
		if initConfigs == nil {
			fmt.Println("\nConfiguring test scenarios...")
			fmt.Println("Add at least 2 configurations to compare (e.g., baseline, treatment, optimized)")

			configs = []string{}
			for {
				var configName string
				prompt := &survey.Input{
					Message: fmt.Sprintf("Configuration #%d name (or press Enter to finish):", len(configs)+1),
					Help:    "Enter a configuration name (e.g., baseline, optimized)",
				}

				// First two configs are required
				if len(configs) < 2 {
					if err := survey.AskOne(prompt, &configName, survey.WithValidator(survey.Required)); err != nil {
						return err
					}
				} else {
					if err := survey.AskOne(prompt, &configName); err != nil {
						return err
					}
					// If user pressed enter (empty string), we're done
					if configName == "" {
						break
					}
				}

				// Trim and validate
				configName = strings.TrimSpace(configName)
				if configName != "" {
					// Check for duplicates
					for _, existing := range configs {
						if existing == configName {
							fmt.Printf("⚠ Configuration '%s' already exists, skipping\n", configName)
							configName = ""
							break
						}
					}

					if configName != "" {
						configs = append(configs, configName)
						fmt.Printf("  ✓ Added: %s\n", configName)
					}
				}
			}
		} else {
			configs = initConfigs
		}
	} else {
		// Non-interactive mode
		testName = args[0]
		configs = initConfigs
	}

	// Validate we have at least 2 configs
	if len(configs) < 2 {
		return fmt.Errorf("at least 2 configurations are required, got %d", len(configs))
	}

	fmt.Printf("\nInitializing workspace: %s\n", testName)
	fmt.Printf("Configurations: %v\n", configs)

	// Create workspace configuration
	config := workspace.WorkspaceConfig{
		TestName:       testName,
		Configurations: configs,
	}

	// Initialize the workspace
	if err := workspace.Initialize(config); err != nil {
		return err
	}

	fmt.Printf("\n✓ Workspace created successfully!\n")
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("1. Create test case directories:\n")
	fmt.Printf("   cd %s/iteration-1\n", testName)
	fmt.Printf("   mkdir -p test-case-1/{%s}/outputs\n", formatConfigsForBash(configs))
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
