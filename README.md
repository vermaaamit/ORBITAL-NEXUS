# ORBITAL-NEXUS

AI-Native Multi-Domain Telecom Network Intelligence & Operations Platform covering **5G NR / RAN**, **RF Intelligence**, **5G Core**, **O-RAN (SMO / Non-RT RIC / Near-RT RIC)**, **AI Anomaly Detection & Forecasting**, **Evidence-Based RCA**, **Digital Twin**, **HACR Recovery Recommendations**, **Approval-Governed Operations**, and **AI Telecom Copilot**.

> **Status & Honesty Note:** This repository implements the **Phase 0–16 vertical slice**, **Phase 20 operator UI (embedded console + Angular workspace scaffold)**, and **Phase 22 local/container deployment baseline** of the [ORBITAL-NEXUS Complete Master Plan](ORBITAL-NEXUS_Complete_Master_Plan.txt). All built-in network telemetry, topology, and controller responses are **explicitly labelled as `SIMULATED`** (`data_origin: "SIMULATED"`). It does not claim O-RAN conformance, production readiness, or live telecom hardware validation. Formal `*_test.go` test suites are scheduled for **Phase 21** as requested in the Master Plan.

---

## Architecture Overview

The 28 logical domain services defined in Section 9 of the Master Plan are grouped into **5 bounded-context Go modules** (plus an optional lightweight Python AI sidecar and Angular frontend) so the entire platform runs comfortably on constrained development hardware (~5.7–8 GB RAM):

| Module | Default Port | Logical Services Owned |
|---|---:|---|
| [`services/gateway`](services/gateway) | `8080` | API Gateway, rate limiting, correlation ID, CORS, health aggregation, embedded Operator Console UI |
| [`services/platform-core`](services/platform-core) | `8081` | Identity & Access (Argon2id, JWT, RBAC, sessions), Connection Manager, Configuration, Notification, Audit |
| [`services/network-domain`](services/network-domain) | `8082` | Inventory, Topology (versioned, provenance, conflicts), Telemetry Ingestion, KPI, Alarms, Incidents, Health/SLA |
| [`services/intelligence`](services/intelligence) | `8083` | Feature Processing, Anomaly Detection, Prediction, Model Governance, RCA, Knowledge Graph, Digital Twin, HACR, Intent/Policy |
| [`services/operations`](services/operations) | `8084` | Approval Workflow, Action Orchestrator, Controller Adapters (Near-RT RIC / SMO O1 / Core), Verification, Rollback, AI Telecom Copilot, Reporting |
| [`ai-engine/`](ai-engine) | `8090` | Optional Python statistical anomaly & forecasting worker (zero-bloat stdlib HTTP server) |
| [`frontend/`](frontend) | `4200` | Angular + TypeScript operator workspace scaffold |

Every Go module strictly follows **Section 14's exact folder structure**: `api/`, `build/`, `client/`, `cmd/<module>-server/main.go`, `dto/`, `entities/`, `gogeneratorspecs/`, `handlers/`, `services/`, `spec/`, `store/`, and `utils/`.

---

## Quick Start (Local Low-RAM Mode)

### 1. Build OpenAPI tool & Go modules
```bash
make tools     # builds .bin/oapi-codegen
make generate  # regenerates api/ and client/ from spec/ + gogeneratorspecs/
make build     # compiles all 5 Go servers into .bin/
```

### 2. Start the platform
```bash
make run-all
```
Open the built-in Operator Console at **http://localhost:8080/**.

Default seeded development accounts (configured via env overrides; change before any shared deployment):
- **Admin:** `admin@orbital-nexus.local` / `OrbitalAdmin!2026` (role: `admin`)
- **Engineer (Approver):** `engineer@orbital-nexus.local` / `OrbitalEng!2026` (role: `approver`)
- **Viewer:** `viewer@orbital-nexus.local` / `OrbitalView!2026` (role: `viewer`)

### 3. Run the 16-Step 5G Degradation & Controlled Recovery Workflow
```bash
make demo
```
This script authenticates, registers a simulated O-RAN/5G source, discovers capabilities, ingests versioned topology & KPIs, detects degradation & raises correlated alarms/incidents, computes AI risk + evidence-based RCA + Digital Twin evaluation + HACR ranked recovery options, validates operator policy, enforces server-side approver authorization, executes an approved action through the simulated Near-RT RIC adapter, verifies post-action telemetry, updates the incident, queries the AI Telecom Copilot, and inspects the immutable audit trail.

### 4. Stop services
```bash
make stop-all
```

---

## Documentation

- [Product Vision](docs/PRODUCT_VISION.md)
- [Architecture Overview](docs/ARCHITECTURE_OVERVIEW.md)
- [Service Catalogue (28 Logical Services)](docs/SERVICE_CATALOGUE.md)
- [API Standards & Code Generation](docs/API_STANDARDS.md)
- [Event Catalogue](docs/EVENT_CATALOGUE.md)
- [Data Model & Persistence Ownership](docs/DATA_MODEL.md)
- [Security Architecture](docs/SECURITY_ARCHITECTURE.md)
- [Integration Guide (O-RAN / SMO / RIC / 5G Core)](docs/INTEGRATION_GUIDE.md)
- [Development Guide](docs/DEVELOPMENT_GUIDE.md)
- [Deployment Guide](docs/DEPLOYMENT_GUIDE.md)
- [Operations Runbook](docs/OPERATIONS_RUNBOOK.md)
- [Architecture Decisions (ADRs)](docs/ARCHITECTURE_DECISIONS.md)
- [Roadmap & Implementation Status](docs/ROADMAP.md)
