# Development Guide

## Prerequisites
- Go 1.24+ (or cached toolchain at `/home/amitverma/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.24.0.linux-amd64/bin/go`)
- `make`
- Optional: Python 3.12+ (for `ai-engine/`), Node.js 20+ (for `frontend/`), Docker Compose v2+

## Standard Code Generation Workflow
1. Edit `services/<module>/spec/<module>_server.yaml` and/or `<module>_client.yaml`.
2. Do **not** manually edit files in `api/` or `client/`.
3. Run `make generate`.
4. Implement transport/validation/authz in `handlers/`, business rules in `services/`, and persistence in `store/`.
5. Run `make build && make vet`.

## Adding a New Domain Module
Copy any existing module under `services/` to preserve the exact Section 14 folder structure, update `go.mod`, `spec/`, `gogeneratorspecs/`, `Makefile`, `go.work`, and `services/gateway` proxy routes.

## Testing Note (Phase 21)
Formal `*_test.go` test suites are intentionally deferred to Phase 21 per the Master Plan. During active development, always verify compilation (`make build`), static checks (`make vet`), service startup (`make run-all`), and the end-to-end 5G workflow (`make demo`).
