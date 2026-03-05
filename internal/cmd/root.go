package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "tbh",
	Short: "A CLI tool for running parallel agent experiments with automatic metric collection",
	Long: `tbh is a command-line tool for running parallel agent experiments
with automatic metric collection and statistical analysis.

It enables developers to objectively compare different approaches, configurations,
or implementations by running controlled experiments and collecting quantitative
evidence about performance, quality, and cost.`,
	Version: "1.0.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags can be added here
	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.tbh.yaml)")
}

// exitWithError prints an error message and exits with code 1
func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}
