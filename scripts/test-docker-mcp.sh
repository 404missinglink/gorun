#!/usr/bin/env bash
set -euo pipefail

IMAGE_TAG="${GO_RUNNER_TEST_IMAGE:-go-runner-mcp:test}"

docker build -t "${IMAGE_TAG}" .
GO_RUNNER_TEST_IMAGE="${IMAGE_TAG}" go test -tags=integration ./internal/integration
