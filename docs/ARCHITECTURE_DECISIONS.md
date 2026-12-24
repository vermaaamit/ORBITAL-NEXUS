# Architecture Decisions (ADRs)

## ADR-001: Five Bounded-Context Go Modules for 28 Logical Services
- **Context**: Section 9 defines 28 logical services; Section 15 notes ~5.7–8 GB dev RAM.
- **Decision**: Package the 28 services into 5 cohesive Go modules (`gateway`, `platform-core`, `network-domain`, `intelligence`, `operations`), each with clear API prefix, schema boundary, and independent OpenAPI specs. Split later only when scaling, security, or team ownership justifies it.

## ADR-002: Strict Section 14 Folder Structure + Echo + oapi-codegen v2
- **Context**: Section 14 mandates exact directories and `oapi-codegen` configs (`echo-server`, `strict-server`, `embedded-spec`, `models`, `client`).
- **Decision**: Enforce the exact 12 directories in every Go module, build `oapi-codegen` v2 into `.bin/oapi-codegen`, and generate `api/` and `client/` strictly from `spec/`.

## ADR-003: Embedded JSON-Persisted Store Default with DB-Ready Interfaces
- **Context**: Running PostgreSQL + InfluxDB + Redis + Kafka + 5 Go services simultaneously exceeds comfortable RAM headroom on a 5.7 GiB host.
- **Decision**: Default `STORE_MODE=embedded` using thread-safe JSON-snapshot stores behind clean `store.Store` interfaces. Ship full PostgreSQL DDL (`deploy/postgres/init.sql`) and Docker Compose (`deploy/docker-compose.yml`) for containerised stacks.

## ADR-004: Zero-Dependency Built-In Console + Angular Workspace Scaffold
- **Context**: Operators need an instant preview with zero `npm install` bloat while preserving the Angular + TypeScript roadmap (Phase 20).
- **Decision**: Serve a clean, live operator console directly from `services/gateway` (embedded HTML/CSS/JS calling real gateway APIs) and scaffold `frontend/` as a standard Angular 18+ standalone workspace.

## ADR-005: Defer Formal `*_test.go` Suites to Phase 21
- **Context**: Master Plan Phase 21 explicitly schedules formal unit/integration/E2E test suites after application code completion.
- **Decision**: Keep compilation, `go vet`, startup checks, and scripted smoke verification (`scripts/demo-workflow.sh`) active now; defer `*_test.go` files until Phase 21.
