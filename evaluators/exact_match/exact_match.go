package exactmatch

import (
    "fmt"

    "your-module/internal/evaluator"
)

type ExactMatchEvaluator struct{}

func (e *ExactMatchEvaluator) Name() string {
    return "exact_match"
}

func (e *ExactMatchEvaluator) Evaluate(
    expected string,
    actual string,
) (evaluator.EvaluationResult, error) {

    passed := expected == actual

    result := evaluator.EvaluationResult{
        Evaluator: e.Name(),
        Passed:    passed,
        Score:     0,
    }

    if passed {
        result.Score = 1
        result.Reason = "Exact match"
    } else {
        result.Reason = fmt.Sprintf(
            "Expected %q, got %q",
            expected,
            actual,
        )
    }

    return result, nil
}
