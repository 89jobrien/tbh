package report

import (
	"fmt"
	"strings"

	"tbh/internal/stats"
)

// GenerateMarkdown generates a human-readable markdown report from benchmark results
func GenerateMarkdown(results *stats.BenchmarkResults) string {
	var sb strings.Builder

	// Header
	sb.WriteString(fmt.Sprintf("# %s - Benchmark Results\n\n", results.TestName))

	// Summary section
	sb.WriteString("## Summary\n\n")
	sb.WriteString(fmt.Sprintf("- **Test Name:** %s\n", results.TestName))
	sb.WriteString(fmt.Sprintf("- **Configurations:** %d\n", len(results.Configurations)))

	// List configurations
	configNames := make([]string, len(results.Configurations))
	for i, config := range results.Configurations {
		configNames[i] = config.Name
	}
	sb.WriteString(fmt.Sprintf("- **Compared:** %s\n", strings.Join(configNames, " vs ")))

	// Determine test case count from first config
	if len(results.Configurations) > 0 {
		testCaseCount := len(results.Configurations[0].Tokens.Values)
		sb.WriteString(fmt.Sprintf("- **Test Cases:** %d\n\n", testCaseCount))
	}

	// Results section
	sb.WriteString("## Results\n\n")

	// Configuration comparison table
	sb.WriteString("### Configuration Comparison\n\n")
	sb.WriteString("| Configuration | Tokens (mean ± stddev) | Time (mean ± stddev) |\n")
	sb.WriteString("|---------------|------------------------|----------------------|\n")

	for _, config := range results.Configurations {
		sb.WriteString(fmt.Sprintf("| %s | %.0f ± %.0f | %.2fs ± %.2fs |\n",
			config.Name,
			config.Tokens.Mean,
			config.Tokens.Stddev,
			config.TimeSeconds.Mean,
			config.TimeSeconds.Stddev))
	}
	sb.WriteString("\n")

	// Deltas section
	if len(results.Deltas) > 0 && len(results.Configurations) > 1 {
		baseline := results.Configurations[0]
		sb.WriteString(fmt.Sprintf("### Deltas vs %s\n\n", baseline.Name))

		// Group deltas by configuration
		for i := 1; i < len(results.Configurations); i++ {
			config := results.Configurations[i]
			tokenDeltaIdx := (i - 1) * 2
			timeDeltaIdx := tokenDeltaIdx + 1

			if timeDeltaIdx < len(results.Deltas) {
				tokenDelta := results.Deltas[tokenDeltaIdx]
				timeDelta := results.Deltas[timeDeltaIdx]

				sb.WriteString(fmt.Sprintf("**%s:**\n\n", config.Name))
				sb.WriteString(fmt.Sprintf("- **Tokens:** %s%.0f (%s%.1f%%)\n",
					formatSign(tokenDelta.AbsoluteDelta),
					tokenDelta.AbsoluteDelta,
					formatSign(tokenDelta.PercentageChange),
					tokenDelta.PercentageChange))
				sb.WriteString(fmt.Sprintf("- **Time:** %s%.2fs (%s%.1f%%)\n\n",
					formatSign(timeDelta.AbsoluteDelta),
					timeDelta.AbsoluteDelta,
					formatSign(timeDelta.PercentageChange),
					timeDelta.PercentageChange))
			}
		}
	}

	// Per-test-case breakdown
	sb.WriteString("## Per-Test-Case Results\n\n")
	if len(results.Configurations) > 0 {
		testCaseCount := len(results.Configurations[0].Tokens.Values)

		for testIdx := 0; testIdx < testCaseCount; testIdx++ {
			sb.WriteString(fmt.Sprintf("### Test Case %d\n\n", testIdx+1))
			sb.WriteString("| Configuration | Tokens | Time (s) |\n")
			sb.WriteString("|---------------|--------|----------|\n")

			for _, config := range results.Configurations {
				if testIdx < len(config.Tokens.Values) {
					sb.WriteString(fmt.Sprintf("| %s | %.0f | %.2f |\n",
						config.Name,
						config.Tokens.Values[testIdx],
						config.TimeSeconds.Values[testIdx]))
				}
			}
			sb.WriteString("\n")
		}
	}

	// Recommendations section
	sb.WriteString("## Recommendations\n\n")
	sb.WriteString(generateRecommendations(results))

	return sb.String()
}

// formatSign returns "+" for positive numbers, "-" for negative, "" for zero
func formatSign(value float64) string {
	if value > 0 {
		return "+"
	} else if value < 0 {
		return ""
	}
	return ""
}

// generateRecommendations generates actionable recommendations based on the results
func generateRecommendations(results *stats.BenchmarkResults) string {
	var sb strings.Builder

	if len(results.Configurations) < 2 {
		sb.WriteString("Need at least 2 configurations to compare.\n")
		return sb.String()
	}

	baseline := results.Configurations[0]
	bestTokenConfig := baseline.Name
	bestTokenValue := baseline.Tokens.Mean
	bestTimeConfig := baseline.Name
	bestTimeValue := baseline.TimeSeconds.Mean

	// Find best configurations
	for _, config := range results.Configurations {
		if config.Tokens.Mean < bestTokenValue {
			bestTokenValue = config.Tokens.Mean
			bestTokenConfig = config.Name
		}
		if config.TimeSeconds.Mean < bestTimeValue {
			bestTimeValue = config.TimeSeconds.Mean
			bestTimeConfig = config.Name
		}
	}

	// Generate recommendations
	if bestTokenConfig == bestTimeConfig && bestTokenConfig != baseline.Name {
		sb.WriteString(fmt.Sprintf("**%s** shows improvements across all metrics:\n\n", bestTokenConfig))
		tokenImprovement := ((baseline.Tokens.Mean - bestTokenValue) / baseline.Tokens.Mean) * 100
		timeImprovement := ((baseline.TimeSeconds.Mean - bestTimeValue) / baseline.TimeSeconds.Mean) * 100
		sb.WriteString(fmt.Sprintf("- %.1f%% reduction in token usage\n", tokenImprovement))
		sb.WriteString(fmt.Sprintf("- %.1f%% reduction in execution time\n\n", timeImprovement))
		sb.WriteString(fmt.Sprintf("**Recommendation:** Adopt **%s** configuration.\n", bestTokenConfig))
	} else if bestTokenConfig != baseline.Name || bestTimeConfig != baseline.Name {
		sb.WriteString("Results show trade-offs between configurations:\n\n")
		if bestTokenConfig != baseline.Name {
			tokenImprovement := ((baseline.Tokens.Mean - bestTokenValue) / baseline.Tokens.Mean) * 100
			sb.WriteString(fmt.Sprintf("- **%s** uses %.1f%% fewer tokens\n", bestTokenConfig, tokenImprovement))
		}
		if bestTimeConfig != baseline.Name {
			timeImprovement := ((baseline.TimeSeconds.Mean - bestTimeValue) / baseline.TimeSeconds.Mean) * 100
			sb.WriteString(fmt.Sprintf("- **%s** runs %.1f%% faster\n\n", bestTimeConfig, timeImprovement))
		}
		sb.WriteString("**Recommendation:** Choose configuration based on your optimization priority (cost vs speed).\n")
	} else {
		sb.WriteString(fmt.Sprintf("**%s** remains the best configuration across all metrics.\n\n", baseline.Name))
		sb.WriteString("**Recommendation:** Continue using current configuration.\n")
	}

	return sb.String()
}
