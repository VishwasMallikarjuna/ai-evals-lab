package evaluator

type Evaluator interface {
    Name() string

    Evaluate(
        expected string,
        actual string,
    ) (EvaluationResult, error)
}
