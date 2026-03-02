package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"gorun/internal/config"
)

const localExecutionImage = "local"

type ExecuteRequest struct {
	Code      string
	TimeoutMS int
	Stdin     string
	Args      []string
}

type ExecuteResult struct {
	Stdout       string
	Stderr       string
	ExitCode     int
	DurationMS   int64
	Image        string
	TimedOut     bool
	CompileError bool
}

type Runner struct {
	cfg config.Config
}

func New(cfg config.Config) *Runner {
	return &Runner{cfg: cfg}
}

func (r *Runner) ExecuteGo(ctx context.Context, req ExecuteRequest) (ExecuteResult, error) {
	if strings.TrimSpace(req.Code) == "" {
		return ExecuteResult{}, fmt.Errorf("%w: code is required", ErrInvalidInput)
	}

	timeoutMS := req.TimeoutMS
	if timeoutMS <= 0 {
		timeoutMS = r.cfg.DefaultTimeoutMS
	}
	if timeoutMS > r.cfg.MaxTimeoutMS {
		return ExecuteResult{}, fmt.Errorf("%w: timeout_ms exceeds max (%d)", ErrInvalidInput, r.cfg.MaxTimeoutMS)
	}

	tempDir, err := os.MkdirTemp("", "go-runner-*")
	if err != nil {
		return ExecuteResult{}, fmt.Errorf("%w: create temp dir: %v", ErrCompile, err)
	}
	defer os.RemoveAll(tempDir)

	mainPath := filepath.Join(tempDir, "main.go")
	if err := os.WriteFile(mainPath, []byte(req.Code), 0o600); err != nil {
		return ExecuteResult{}, fmt.Errorf("%w: write main.go: %v", ErrCompile, err)
	}
	goModPath := filepath.Join(tempDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module sandbox\n\ngo 1.23\n"), 0o600); err != nil {
		return ExecuteResult{}, fmt.Errorf("%w: write go.mod: %v", ErrCompile, err)
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMS)*time.Millisecond)
	defer cancel()

	buildStdout, buildStderr, buildExitCode, buildErr := buildLocal(timeoutCtx, tempDir)
	if buildErr != nil {
		result := ExecuteResult{
			Stdout:       buildStdout,
			Stderr:       strings.TrimSpace(buildStderr),
			ExitCode:     buildExitCode,
			Image:        localExecutionImage,
			CompileError: true,
		}
		if errors.Is(timeoutCtx.Err(), context.DeadlineExceeded) {
			result.TimedOut = true
			if result.Stderr == "" {
				result.Stderr = "execution timed out"
			}
			return result, ErrTimeout
		}
		if result.Stderr == "" && buildErr != nil {
			result.Stderr = buildErr.Error()
		}
		if result.Stderr == "" {
			result.Stderr = "compilation failed"
		}
		return result, fmt.Errorf("%w: %v", ErrCompile, buildErr)
	}

	binaryPath := filepath.Join(tempDir, "run")
	start := time.Now()
	stdout, stderr, exitCode, runErr := runCommand(timeoutCtx, binaryPath, req.Stdin, req.Args)
	durationMS := time.Since(start).Milliseconds()

	result := ExecuteResult{
		Stdout:     stdout,
		Stderr:     stderr,
		ExitCode:   exitCode,
		DurationMS: durationMS,
		Image:      localExecutionImage,
	}

	if runErr == nil {
		return result, nil
	}

	if errors.Is(timeoutCtx.Err(), context.DeadlineExceeded) {
		result.TimedOut = true
		if strings.TrimSpace(result.Stderr) == "" {
			result.Stderr = "execution timed out"
		}
		return result, ErrTimeout
	}

	return result, fmt.Errorf("%w: %v", ErrDocker, runErr)
}

func buildLocal(ctx context.Context, tempDir string) (stdout, stderr string, exitCode int, err error) {
	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", "run", ".")
	cmd.Dir = tempDir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GO111MODULE=on", "GOPROXY=off", "GOSUMDB=off")
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	runErr := cmd.Run()
	if runErr == nil {
		return out.String(), errOut.String(), 0, nil
	}
	ec := 1
	if exitErr, ok := runErr.(*exec.ExitError); ok {
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
			ec = status.ExitStatus()
		}
	}
	return out.String(), errOut.String(), ec, runErr
}

func runCommand(ctx context.Context, binaryPath, stdin string, args []string) (stdout, stderr string, exitCode int, err error) {
	cmd := exec.CommandContext(ctx, binaryPath, args...)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	runErr := cmd.Run()
	if runErr == nil {
		return out.String(), errOut.String(), 0, nil
	}
	ec := 1
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
			ec = status.ExitStatus()
		}
	}
	return out.String(), errOut.String(), ec, runErr
}
