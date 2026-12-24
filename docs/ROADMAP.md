# ORBITAL-NEXUS Roadmap & Implementation Status

| Phase | Description | Status | Notes |
|---:|---|---|---|
| 0 | Product & Architecture Foundation | Done | Docs, ADRs, vertical slice locked to 5G NR cell degradation |
| 1 | Repository & Common Foundation | Done | Section 14 exact folder layout, `oapi-codegen` v2, Makefile, logging, correlation IDs |
| 2 | Platform Infrastructure | Baseline Done | API Gateway, rate limit, CORS, `/metrics`, Docker Compose, Postgres DDL, Helm skeleton |
| 3 | Identity & Security | Baseline Done | Argon2id, JWT HS256, revocable sessions, RBAC (`admin`/`approver`/`operator`/`viewer`), audit |
| 4 | Connection Manager | Done | Registration, auth profiles, secret refs, capability discovery, health & retry metadata |
| 5 | Inventory | Done | Canonical 5G NR/Core/Site/Slice entities with provenance & lifecycle |
| 6 | Topology | Done | Versioned nodes/edges, dependency queries, conflict/incomplete flagging |
| 7 | Telemetry & KPI | Done | Ingestion, unit/timestamp validation, data quality/freshness, KPI catalogue & aggregates |
| 8 | Alarms, Incidents & Health | Done | Normalization, deduplication, correlation, incident lifecycle, cell/site/service health & SLA |
| 9 | AI Intelligence | Baseline Done | Feature vectors, statistical z-score anomaly detection, risk forecasting, model registry, Python sidecar |
| 10 | Evidence-Based RCA | Done | KPI/alarm/topology/change correlation, ranked probable causes, supporting/contradictory evidence |
| 11 | Digital Twin | Done | Versioned virtual network state, scenario simulation & comparison, fidelity/assumptions metadata |
| 12 | HACR | Done | Action catalogue, feasibility/constraints, risk/benefit/horizon ranking, explanations |
| 13 | Intent, Policy & Approval | Done | Intents, policy checks, conflict detection, server-side approval workflow with expiry & RBAC |
| 14 | Action Orchestration & Verification | Done | Preconditions, idempotency, dry-run, simulated RIC/O1/Core adapters, verification & rollback |
| 15 | AI Telecom Copilot | Done | Governed natural-language Q&A backed by live authorized state & evidence citations |
| 16 | O-RAN & SMO Integration Path | Simulated | Adapter interfaces & capability records for O1/A1/E2; live vendor validation pending |
| 17 | 5G Core & RF Expansion | Modelled | Canonical AMF/SMF/UPF & RF KPI models seeded; live SBI adapter pending |
| 18 | Transport, Cloud & LTE | Planned | Extensible entity types reserved |
| 19 | NTN & Future Domains | Planned | Extensible `SATELLITE`/`GATEWAY` entity types reserved |
| 20 | Frontend | Done (Baseline) | Embedded live Operator Console (`:8080`) + Angular standalone workspace scaffold (`frontend/`) |
| 21 | Formal Testing | Deferred | Per Master Plan, formal `*_test.go` & E2E test suites follow application completion |
| 22 | Deployment & Production Readiness | Baseline Done | Dockerfiles, Compose, Postgres DDL, Helm skeleton, dev TLS script |
