package server

import (
	"testing"

	"gorun/internal/config"
)

func TestValidateExecuteGoInput(t *testing.T) {
	cfg := config.Config{MaxTimeoutMS: 5000}

	testCases := []struct {
		name      string
		input     ExecuteGoInput
		shouldErr bool
	}{
		{
			name:      "valid input",
			input:     ExecuteGoInput{Code: "package main\nfunc main() {}", TimeoutMS: 1000},
			shouldErr: false,
		},
		{
			name:      "empty code",
			input:     ExecuteGoInput{Code: "   "},
			shouldErr: true,
		},
		{
			name:      "negative timeout",
			input:     ExecuteGoInput{Code: "package main\nfunc main() {}", TimeoutMS: -1},
			shouldErr: true,
		},
		{
			name:      "timeout exceeds max",
			input:     ExecuteGoInput{Code: "package main\nfunc main() {}", TimeoutMS: 6000},
			shouldErr: true,
		},
		{
			name:      "valid with stdin and args",
			input:     ExecuteGoInput{Code: "package main\nfunc main() {}", Stdin: "hi", Args: []string{"a", "b"}},
			shouldErr: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			input := tc.input
			err := validateExecuteGoInput(cfg, &input)
			if tc.shouldErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.shouldErr && err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}
}

func TestToolErrorIncludesOutputWhenProvided(t *testing.T) {
	result := toolError("failed", ExecuteGoOutput{
		Stdout:   "out",
		Stderr:   "err",
		ExitCode: 1,
	})

	if !result.IsError {
		t.Fatalf("expected IsError=true")
	}
	if len(result.Content) == 0 {
		t.Fatalf("expected content")
	}
}
