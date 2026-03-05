package stats

import (
	"fmt"
	"math"
	"os"
	"path/filepath"

	"tbh/internal/metrics"
)

// CalculateMean calculates the mean of a slice of float64 values
func CalculateMean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// CalculateStddev calculates the standard deviation of a slice of float64 values
func CalculateStddev(values []float64) float64 {
	if len(values) <= 1 {
		return 0
	}

	mean := CalculateMean(values)
	sumSquaredDiff := 0.0
	for _, v := range values {
		diff := v - mean
		sumSquaredDiff += diff * diff
	}

	variance := sumSquaredDiff / float64(len(values)-1)
	return math.Sqrt(variance)
}

// AggregateMetrics aggregates timing metrics from all test cases in a workspace
func AggregateMetrics(workspacePath string) (*BenchmarkResults, error) {
	// Scan workspace for test cases
	testCases, err := scanTestCases(workspacePath)
	if err != nil {
		return nil, fmt.Errorf("failed to scan test cases: %w", err)
	}

	if len(testCases) == 0 {
		return nil, fmt.Errorf("no test cases found in %s", workspacePath)
	}

	// Determine test name from workspace path
	testName := filepath.Base(filepath.Dir(workspacePath))

	// Get all configurations from the first test case
	firstTestCase := filepath.Join(workspacePath, testCases[0])
	configs, err := getConfigurations(firstTestCase)
	if err != nil {
		return nil, fmt.Errorf("failed to get configurations: %w", err)
	}

	// Aggregate data for each configuration
	results := &BenchmarkResults{
		TestName:       testName,
		Configurations: make([]ConfigurationResults, 0, len(configs)),
		Deltas:         make([]Delta, 0),
	}

	for _, config := range configs {
		configResult, err := aggregateConfiguration(workspacePath, testCases, config)
		if err != nil {
			return nil, fmt.Errorf("failed to aggregate configuration %s: %w", config, err)
		}
		results.Configurations = append(results.Configurations, configResult)
	}

	// Calculate deltas (compare each config to baseline)
	if len(results.Configurations) > 0 {
		baseline := results.Configurations[0]
		for i := 1; i < len(results.Configurations); i++ {
			treatment := results.Configurations[i]
			results.Deltas = append(results.Deltas, calculateDeltas(baseline, treatment)...)
		}
	}

	return results, nil
}

// aggregateConfiguration aggregates metrics for a single configuration across all test cases
func aggregateConfiguration(workspacePath string, testCases []string, config string) (ConfigurationResults, error) {
	var tokenValues []float64
	var timeValues []float64

	for _, testCase := range testCases {
		runPath := filepath.Join(workspacePath, testCase, config)

		// Read timing metrics
		timing, err := metrics.ReadTiming(runPath)
		if err != nil {
			// Skip missing timing data
			continue
		}

		tokenValues = append(tokenValues, float64(timing.TotalTokens))
		timeValues = append(timeValues, timing.TotalDurationSeconds)
	}

	if len(tokenValues) == 0 {
		return ConfigurationResults{}, fmt.Errorf("no timing data found for configuration %s", config)
	}

	return ConfigurationResults{
		Name: config,
		PassRate: StatisticalSummary{
			Mean:   1.0, // TODO: Calculate from grading data when implemented
			Stddev: 0.0,
			Values: []float64{1.0},
		},
		Tokens: StatisticalSummary{
			Mean:   CalculateMean(tokenValues),
			Stddev: CalculateStddev(tokenValues),
			Values: tokenValues,
		},
		TimeSeconds: StatisticalSummary{
			Mean:   CalculateMean(timeValues),
			Stddev: CalculateStddev(timeValues),
			Values: timeValues,
		},
	}, nil
}

// calculateDeltas calculates the deltas between baseline and treatment configurations
func calculateDeltas(baseline, treatment ConfigurationResults) []Delta {
	deltas := []Delta{}

	// Token delta
	tokenDelta := treatment.Tokens.Mean - baseline.Tokens.Mean
	tokenPct := 0.0
	if baseline.Tokens.Mean != 0 {
		tokenPct = (tokenDelta / baseline.Tokens.Mean) * 100
	}
	deltas = append(deltas, Delta{
		Metric:           "tokens",
		BaselineValue:    baseline.Tokens.Mean,
		TreatmentValue:   treatment.Tokens.Mean,
		AbsoluteDelta:    tokenDelta,
		PercentageChange: tokenPct,
	})

	// Time delta
	timeDelta := treatment.TimeSeconds.Mean - baseline.TimeSeconds.Mean
	timePct := 0.0
	if baseline.TimeSeconds.Mean != 0 {
		timePct = (timeDelta / baseline.TimeSeconds.Mean) * 100
	}
	deltas = append(deltas, Delta{
		Metric:           "time_seconds",
		BaselineValue:    baseline.TimeSeconds.Mean,
		TreatmentValue:   treatment.TimeSeconds.Mean,
		AbsoluteDelta:    timeDelta,
		PercentageChange: timePct,
	})

	return deltas
}

// scanTestCases scans for test case directories in the workspace
func scanTestCases(workspacePath string) ([]string, error) {
	entries, err := os.ReadDir(workspacePath)
	if err != nil {
		return nil, err
	}

	var testCases []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// Skip benchmark files
		name := entry.Name()
		if name == "benchmark.json" || name == "benchmark.md" {
			continue
		}

		testCases = append(testCases, name)
	}

	return testCases, nil
}

// getConfigurations gets all configuration directories from a test case
func getConfigurations(testCasePath string) ([]string, error) {
	entries, err := os.ReadDir(testCasePath)
	if err != nil {
		return nil, err
	}

	var configs []string
	for _, entry := range entries {
		if entry.IsDir() {
			configs = append(configs, entry.Name())
		}
	}

	return configs, nil
}
