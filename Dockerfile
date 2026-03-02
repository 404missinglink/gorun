FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/go-runner-mcp ./cmd/go-runner-mcp

FROM golang:1.26-alpine
COPY --from=builder /out/go-runner-mcp /usr/local/bin/go-runner-mcp
CMD ["go-runner-mcp"]
