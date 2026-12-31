
package exactmatch

import (
    "context"
    "testing"
)

func TestExactMatchEvaluator_Evaluate(t *testing.T) {
    evaluator := New()

    tests := []struct {
        name     string
        expected string
        actual   string
        wantPass bool
        wantScore float64
    }{
        {
            name:      "matching strings",
            expected:  "Paris",
            actual:    "Paris",
            wantPass:  true,
            wantScore: 1.0,
        },
        {
            name:      "different strings",
            expected:  "Paris",
            actual:    "London",
            wantPass:  false,
            wantScore: 0.0,
        },
        {
            name:      "empty strings",
            expected:  "",
            actual:    "",
            wantPass:  true,
            wantScore: 1.0,
        },
        {
            name:      "whitespace difference",
            expected:  "Paris",
            actual:    " Paris ",
            wantPass:  false,
            wantScore: 0.0,
        },
        {
            name:      "case difference",
            expected:  "Paris",
            actual:    "paris",
            wantPass:  false,
            wantScore: 0.0,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := evaluator.Evaluate(
                context.Background(),
                tt.expected,
                tt.actual,
            )

            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }

            if result.Passed != tt.wantPass {
                t.Errorf(
                    "Passed = %v, want %v",
                    result.Passed,
                    tt.wantPass,
                )
            }

            if result.Score != tt.wantScore {
                t.Errorf(
                    "Score = %v, want %v",
                    result.Score,
                    tt.wantScore,
                )
            }

            if result.Duration < 0 {
                t.Errorf("Duration cannot be negative")
            }
        })
    }
}

func TestExactMatchEvaluator_CanceledContext(t *testing.T) {
    e := New()

    ctx, cancel := context.WithCancel(context.Background())
    cancel()

    _, err := e.Evaluate(ctx, "Paris", "Paris")

    if err == nil {
        t.Fatal("expected context cancellation error")
    }
}
