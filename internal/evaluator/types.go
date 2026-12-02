package evaluator

type TestCase struct {
    ID        string `json:"id"`
    Input     string `json:"input"`
    Expected  string `json:"expected"`
    Actual    string `json:"actual"`
    Evaluator string `json:"evaluator"`
}

type EvaluationResult struct {
    TestCaseID string
    Evaluator  string
    Passed     bool
    Score      float64
    Reason     string
}
