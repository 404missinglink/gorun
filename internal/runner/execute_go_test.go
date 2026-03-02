package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gorun/internal/config"
)

func testConfig() config.Config {
	return config.Config{
		DockerImage:      "golang:1.23-alpine",
		ExecutionImage:   "alpine:3.19",
		DefaultTimeoutMS: 1000,
		MaxTimeoutMS:     5000,
		MemoryLimit:      "256m",
		CPULimit:         "1.0",
		PidsLimit:        64,
	}
}

func TestExecuteGoRejectsEmptyCode(t *testing.T) {
	r := New(testConfig())
	_, err := r.ExecuteGo(context.Background(), ExecuteRequest{})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestExecuteGoRejectsTooLargeTimeout(t *testing.T) {
	r := New(testConfig())
	_, err := r.ExecuteGo(context.Background(), ExecuteRequest{
		Code:      "package main\nfunc main(){}",
		TimeoutMS: 6000,
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestExecuteGoSuccess(t *testing.T) {
	r := New(testConfig())
	out, err := r.ExecuteGo(context.Background(), ExecuteRequest{
		Code:      "package main\nimport \"fmt\"\nfunc main(){ fmt.Println(\"hello\") }",
		TimeoutMS: 2000,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(out.Stdout, "hello") {
		t.Fatalf("unexpected stdout: %q", out.Stdout)
	}
	if out.ExitCode != 0 {
		t.Fatalf("unexpected exit code: %d", out.ExitCode)
	}
	if out.TimedOut {
		t.Fatalf("expected TimedOut=false")
	}
	if out.Image != localExecutionImage {
		t.Fatalf("expected image %q, got %q", localExecutionImage, out.Image)
	}
}

func TestExecuteGoTimeoutMapsToErrTimeout(t *testing.T) {
	r := New(testConfig())
	_, err := r.ExecuteGo(context.Background(), ExecuteRequest{
		Code:      "package main\nimport \"time\"\nfunc main(){ time.Sleep(1*time.Hour) }",
		TimeoutMS: 1,
	})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("expected ErrTimeout, got %v", err)
	}
}

func TestExecuteGoCompileFailureMapsToErrCompile(t *testing.T) {
	r := New(testConfig())
	out, err := r.ExecuteGo(context.Background(), ExecuteRequest{
		Code: "package main\nfunc main() {",
	})
	if !errors.Is(err, ErrCompile) {
		t.Fatalf("expected ErrCompile, got %v", err)
	}
	if out.Stderr == "" {
		t.Fatalf("expected compile stderr")
	}
	if out.ExitCode != 1 {
		t.Fatalf("expected compile exit code 1, got %d", out.ExitCode)
	}
	if !out.CompileError {
		t.Fatalf("expected CompileError=true on compile failure")
	}
}

func TestExecuteGoStdin(t *testing.T) {
	r := New(testConfig())
	code := `package main
import ("bufio"; "fmt"; "os")
func main() {
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() { fmt.Println(s.Text()) }
}`
	out, err := r.ExecuteGo(context.Background(), ExecuteRequest{
		Code:  code,
		Stdin: "line1\nline2\n",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if out.Stdout != "line1\nline2\n" {
		t.Fatalf("unexpected stdout: %q", out.Stdout)
	}
}

func TestExecuteGoArgs(t *testing.T) {
	r := New(testConfig())
	code := `package main
import ("fmt"; "os")
func main() {
	for i, a := range os.Args[1:] { fmt.Printf("%d:%s\n", i, a) }
}`
	out, err := r.ExecuteGo(context.Background(), ExecuteRequest{
		Code: code,
		Args: []string{"one", "two"},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if out.Stdout != "0:one\n1:two\n" {
		t.Fatalf("unexpected stdout: %q", out.Stdout)
	}
}

func TestExecuteGoDurationSet(t *testing.T) {
	r := New(testConfig())
	out, err := r.ExecuteGo(context.Background(), ExecuteRequest{
		Code:      "package main\nimport \"time\"\nfunc main(){ time.Sleep(20*time.Millisecond) }",
		TimeoutMS: 2000,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.DurationMS <= 0 {
		t.Fatalf("expected duration > 0, got %d", out.DurationMS)
	}
}

func TestBuildLocalWritesBinary(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatalf("write main.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "go.mod"), []byte("module sandbox\n\ngo 1.23\n"), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	_, _, exitCode, err := buildLocal(ctx, tempDir)
	if err != nil {
		t.Fatalf("buildLocal error: %v", err)
	}
	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", exitCode)
	}
	if _, statErr := os.Stat(filepath.Join(tempDir, "run")); statErr != nil {
		t.Fatalf("expected output binary: %v", statErr)
	}
}
