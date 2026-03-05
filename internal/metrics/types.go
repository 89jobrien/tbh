package metrics

// TimingMetrics represents the timing.json schema
type TimingMetrics struct {
	TotalTokens          int     `json:"total_tokens"`
	DurationMs           int     `json:"duration_ms"`
	TotalDurationSeconds float64 `json:"total_duration_seconds"`
}

// Expectation represents a single assertion in grading results
type Expectation struct {
	Text     string `json:"text"`
	Passed   bool   `json:"passed"`
	Evidence string `json:"evidence"`
}

// GradingResults represents the grading.json schema
type GradingResults struct {
	Expectations []Expectation `json:"expectations"`
}
