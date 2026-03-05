package workspace

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ScanWorkspaces finds all workspace directories in the current directory
func ScanWorkspaces() ([]string, error) {
	entries, err := os.ReadDir(".")
	if err != nil {
		return nil, err
	}

	var workspaces []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// Check if directory contains iteration-* subdirectories
		iterationPath := filepath.Join(entry.Name(), "iteration-1")
		if _, err := os.Stat(iterationPath); err == nil {
			workspaces = append(workspaces, entry.Name())
		}
	}

	sort.Strings(workspaces)
	return workspaces, nil
}

// ScanIterations finds all iteration directories in a workspace
func ScanIterations(workspace string) ([]string, error) {
	entries, err := os.ReadDir(workspace)
	if err != nil {
		return nil, err
	}

	var iterations []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// Check if directory name starts with "iteration-"
		if strings.HasPrefix(entry.Name(), "iteration-") {
			iterations = append(iterations, entry.Name())
		}
	}

	sort.Strings(iterations)
	return iterations, nil
}

// ScanTestCases finds all test case directories in an iteration
func ScanTestCases(workspace, iteration string) ([]string, error) {
	iterationPath := filepath.Join(workspace, iteration)
	entries, err := os.ReadDir(iterationPath)
	if err != nil {
		return nil, err
	}

	var testCases []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// Skip files like benchmark.json, benchmark.md
		if strings.HasPrefix(entry.Name(), "benchmark") {
			continue
		}

		testCases = append(testCases, entry.Name())
	}

	sort.Strings(testCases)
	return testCases, nil
}

// ScanConfigurations finds all configuration directories in a test case
func ScanConfigurations(workspace, iteration, testCase string) ([]string, error) {
	testCasePath := filepath.Join(workspace, iteration, testCase)
	entries, err := os.ReadDir(testCasePath)
	if err != nil {
		return nil, err
	}

	var configs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		configs = append(configs, entry.Name())
	}

	sort.Strings(configs)
	return configs, nil
}
