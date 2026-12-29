package evaluator

import "context"

type Evaluator interface {
    Name() string

    Evaluate(
        ctx context.Context,
        expected string,
        actual string,
    ) (EvaluationResult, error)
}
