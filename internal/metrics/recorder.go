package metrics

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// RecordTiming records timing metrics to a timing.json file
func RecordTiming(runPath string, tokens int, durationSeconds float64) error {
	// Validate inputs
	if tokens < 0 {
		return fmt.Errorf("tokens must be non-negative, got %d", tokens)
	}
	if durationSeconds < 0 {
		return fmt.Errorf("duration must be non-negative, got %.2f", durationSeconds)
	}

	// Check if run path exists
	if _, err := os.Stat(runPath); os.IsNotExist(err) {
		return fmt.Errorf("run path does not exist: %s\nHint: Create the directory first with: mkdir -p %s", runPath, runPath)
	}

	// Construct timing file path
	timingPath := filepath.Join(runPath, "timing.json")

	// Check if timing.json already exists
	if _, err := os.Stat(timingPath); err == nil {
		return fmt.Errorf("timing.json already exists at %s\nHint: Use a different run path or remove the existing file", timingPath)
	}

	// Create timing metrics
	metrics := TimingMetrics{
		TotalTokens:          tokens,
		DurationMs:           int(durationSeconds * 1000),
		TotalDurationSeconds: durationSeconds,
	}

	// Write to file atomically (write to temp file, then rename)
	if err := writeTimingAtomic(timingPath, metrics); err != nil {
		return fmt.Errorf("failed to write timing metrics: %w", err)
	}

	return nil
}

// writeTimingAtomic writes timing metrics atomically to prevent corruption
func writeTimingAtomic(path string, metrics TimingMetrics) error {
	// Create temp file in the same directory (ensures same filesystem for atomic rename)
	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, ".timing-*.json.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()

	// Ensure cleanup on error
	defer func() {
		tmpFile.Close()
		// Remove temp file if it still exists (i.e., rename didn't happen)
		os.Remove(tmpPath)
	}()

	// Marshal to JSON with indentation for readability
	data, err := json.MarshalIndent(metrics, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal metrics: %w", err)
	}

	// Write to temp file
	if _, err := tmpFile.Write(data); err != nil {
		return fmt.Errorf("failed to write to temp file: %w", err)
	}

	// Sync to ensure data is written to disk
	if err := tmpFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync temp file: %w", err)
	}

	// Close temp file before rename
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}

// ReadTiming reads timing metrics from a timing.json file
func ReadTiming(runPath string) (*TimingMetrics, error) {
	timingPath := filepath.Join(runPath, "timing.json")

	data, err := os.ReadFile(timingPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read timing.json: %w", err)
	}

	var metrics TimingMetrics
	if err := json.Unmarshal(data, &metrics); err != nil {
		return nil, fmt.Errorf("failed to parse timing.json: %w", err)
	}

	return &metrics, nil
}
