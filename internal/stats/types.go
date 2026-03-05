package stats

// StatisticalSummary contains aggregated statistical data
type StatisticalSummary struct {
	Mean   float64   `json:"mean"`
	Stddev float64   `json:"stddev,omitempty"`
	Values []float64 `json:"values"`
}

// ConfigurationResults contains all metrics for a single configuration
type ConfigurationResults struct {
	Name        string             `json:"name"`
	PassRate    StatisticalSummary `json:"pass_rate"`
	Tokens      StatisticalSummary `json:"tokens"`
	TimeSeconds StatisticalSummary `json:"time_seconds"`
}

// Delta represents the difference between two configurations
type Delta struct {
	Metric            string  `json:"metric"`
	BaselineValue     float64 `json:"baseline_value"`
	TreatmentValue    float64 `json:"treatment_value"`
	AbsoluteDelta     float64 `json:"absolute_delta"`
	PercentageChange  float64 `json:"percentage_change"`
}

// BenchmarkResults represents the complete benchmark.json schema
type BenchmarkResults struct {
	TestName       string                 `json:"test_name"`
	Configurations []ConfigurationResults `json:"configurations"`
	Deltas         []Delta                `json:"deltas"`
}
