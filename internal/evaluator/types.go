
package evaluator

import "time"

// TestCase represents a single evaluation scenario.
type TestCase struct {
    ID        string            `json:"id"`
    Input     string            `json:"input"`
    Expected  string            `json:"expected"`
    Actual    string            `json:"actual"`
    Evaluator string            `json:"evaluator"`
    Metadata  map[string]string `json:"metadata,omitempty"`
}

// EvaluationResult represents the outcome of evaluating a test case.
type EvaluationResult struct {
    TestCaseID string        `json:"test_case_id"`
    Evaluator  string        `json:"evaluator"`
    Passed     bool          `json:"passed"`
    Score      float64       `json:"score"`
    Reason     string        `json:"reason"`
    Duration   time.Duration `json:"duration"`
}

// EvaluationSummary represents aggregated evaluation results.
type EvaluationSummary struct {
    TotalCases  int     `json:"total_cases"`
    Passed      int     `json:"passed"`
    Failed      int     `json:"failed"`
    PassRate    float64 `json:"pass_rate"`
}
