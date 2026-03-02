package runner

import "errors"

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrTimeout      = errors.New("execution timed out")
	ErrDocker       = errors.New("docker execution failed")
	ErrCompile      = errors.New("compile failed")
)
