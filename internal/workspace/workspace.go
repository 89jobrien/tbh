package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// WorkspaceConfig holds the configuration for workspace initialization
type WorkspaceConfig struct {
	TestName       string
	Configurations []string
}

// ValidateConfigName checks if a configuration name is valid
// Valid names: alphanumeric, hyphens, underscores (no spaces or special chars)
func ValidateConfigName(name string) error {
	if name == "" {
		return fmt.Errorf("configuration name cannot be empty")
	}

	// Allow alphanumeric, hyphens, and underscores
	validName := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid configuration name '%s': must contain only letters, numbers, hyphens, and underscores", name)
	}

	return nil
}

// ValidateTestName checks if a test name is valid
func ValidateTestName(name string) error {
	if name == "" {
		return fmt.Errorf("test name cannot be empty")
	}

	// Allow alphanumeric, hyphens, and underscores
	validName := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid test name '%s': must contain only letters, numbers, hyphens, and underscores", name)
	}

	return nil
}

// Initialize creates a new workspace with the given configuration
func Initialize(config WorkspaceConfig) error {
	// Validate test name
	if err := ValidateTestName(config.TestName); err != nil {
		return err
	}

	// Validate all configuration names
	for _, cfg := range config.Configurations {
		if err := ValidateConfigName(cfg); err != nil {
			return err
		}
	}

	// Check if workspace already exists
	if _, err := os.Stat(config.TestName); err == nil {
		return fmt.Errorf("workspace '%s' already exists\nHint: Choose a different name or remove the existing directory", config.TestName)
	}

	// Create workspace structure
	if err := createWorkspaceStructure(config); err != nil {
		// Cleanup on failure
		os.RemoveAll(config.TestName)
		return fmt.Errorf("failed to create workspace: %w", err)
	}

	return nil
}

// createWorkspaceStructure creates the directory structure for the workspace
func createWorkspaceStructure(config WorkspaceConfig) error {
	// Create base workspace directory
	if err := os.MkdirAll(config.TestName, 0755); err != nil {
		return err
	}

	// Create iteration-1 directory
	iterationPath := filepath.Join(config.TestName, "iteration-1")
	if err := os.MkdirAll(iterationPath, 0755); err != nil {
		return err
	}

	// Create a README in the workspace
	readmePath := filepath.Join(config.TestName, "README.md")
	readmeContent := generateWorkspaceReadme(config)
	if err := os.WriteFile(readmePath, []byte(readmeContent), 0644); err != nil {
		return err
	}

	return nil
}

// generateWorkspaceReadme creates a README for the workspace
func generateWorkspaceReadme(config WorkspaceConfig) string {
	return fmt.Sprintf(`# %s Test Workspace

This workspace contains test results for the %s experiment.

## Configurations

`, config.TestName, config.TestName) +
		formatConfigList(config.Configurations) +
		`

## Directory Structure

Each test case should be organized as:

` + "```" + `
iteration-N/
├── test-case-1/
│   ├── <config-name>/
│   │   ├── outputs/
│   │   ├── timing.json
│   │   └── grading.json
│   └── ...
└── benchmark.json
` + "```" + `

## Usage

1. Create test case directories manually:
   ` + "```bash" + `
   mkdir -p iteration-1/test-case-1/{` + formatConfigListBash(config.Configurations) + `}/outputs
   ` + "```" + `

2. Run your experiments (spawn agents)

3. Record metrics:
   ` + "```bash" + `
   testbench record timing --run iteration-1/test-case-1/<config> --tokens X --duration Y
   ` + "```" + `

4. Generate benchmark:
   ` + "```bash" + `
   testbench benchmark --workspace iteration-1
   ` + "```" + `

5. View report:
   ` + "```bash" + `
   cat iteration-1/benchmark.md
   ` + "```" + `
`
}

// formatConfigList formats configurations as a markdown list
func formatConfigList(configs []string) string {
	result := ""
	for _, cfg := range configs {
		result += fmt.Sprintf("- %s\n", cfg)
	}
	return result
}

// formatConfigListBash formats configurations for bash brace expansion
func formatConfigListBash(configs []string) string {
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

// GetIterationPath returns the path for a specific iteration
func GetIterationPath(testName string, iteration int) string {
	return filepath.Join(testName, fmt.Sprintf("iteration-%d", iteration))
}

// GetTestCasePath returns the path for a specific test case
func GetTestCasePath(testName string, iteration int, testCase string) string {
	return filepath.Join(GetIterationPath(testName, iteration), testCase)
}

// GetRunPath returns the path for a specific configuration run
func GetRunPath(testName string, iteration int, testCase string, config string) string {
	return filepath.Join(GetTestCasePath(testName, iteration, testCase), config)
}
