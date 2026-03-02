package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultImage          = "golang:1.23-alpine"
	defaultExecutionImage = "alpine:3.19"
	defaultTimeoutMS      = 5_000
	defaultMaxTimeoutMS   = 20_000
	defaultMemoryLimit    = "256m"
	defaultCPULimit       = "1.0"
	defaultPidsLimit      = 64
)

type Config struct {
	DockerImage      string
	ExecutionImage   string
	WorkDir          string // When set (e.g. in Docker), temp dirs are created here so they can be mounted from host
	HostWorkDir      string // When set with WorkDir, this is the host path for docker -v (required when server runs in Docker)
	DefaultTimeoutMS int
	MaxTimeoutMS     int
	MemoryLimit      string
	CPULimit         string
	PidsLimit        int
}

func Load() (Config, error) {
	cfg := Config{
		DockerImage:      getEnv("GO_RUNNER_DOCKER_IMAGE", defaultImage),
		ExecutionImage:   getEnv("GO_RUNNER_EXECUTION_IMAGE", defaultExecutionImage),
		WorkDir:          strings.TrimRight(getEnv("GO_RUNNER_WORK_DIR", ""), "/"),
		HostWorkDir:      strings.TrimRight(getEnv("GO_RUNNER_HOST_WORK_DIR", ""), "/"),
		DefaultTimeoutMS: defaultTimeoutMS,
		MaxTimeoutMS:     defaultMaxTimeoutMS,
		MemoryLimit:      getEnv("GO_RUNNER_MEMORY_LIMIT", defaultMemoryLimit),
		CPULimit:         getEnv("GO_RUNNER_CPU_LIMIT", defaultCPULimit),
		PidsLimit:        defaultPidsLimit,
	}

	var err error
	cfg.DefaultTimeoutMS, err = getEnvInt("GO_RUNNER_DEFAULT_TIMEOUT_MS", cfg.DefaultTimeoutMS)
	if err != nil {
		return Config{}, err
	}
	cfg.MaxTimeoutMS, err = getEnvInt("GO_RUNNER_MAX_TIMEOUT_MS", cfg.MaxTimeoutMS)
	if err != nil {
		return Config{}, err
	}
	cfg.PidsLimit, err = getEnvInt("GO_RUNNER_PIDS_LIMIT", cfg.PidsLimit)
	if err != nil {
		return Config{}, err
	}
	if cfg.DefaultTimeoutMS <= 0 {
		return Config{}, fmt.Errorf("GO_RUNNER_DEFAULT_TIMEOUT_MS must be > 0")
	}
	if cfg.MaxTimeoutMS < cfg.DefaultTimeoutMS {
		return Config{}, fmt.Errorf("GO_RUNNER_MAX_TIMEOUT_MS must be >= GO_RUNNER_DEFAULT_TIMEOUT_MS")
	}
	if cfg.PidsLimit <= 0 {
		return Config{}, fmt.Errorf("GO_RUNNER_PIDS_LIMIT must be > 0")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return parsed, nil
}
