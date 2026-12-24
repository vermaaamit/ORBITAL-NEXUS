# Architecture Overview

ORBITAL-NEXUS implements the 6-layer logical architecture defined in Section 5 of the Master Plan, packaged into 5 bounded-context Go modules, an optional Python AI sidecar, and an Angular/embedded operator UI.

```mermaid
flowchart TD
    UI["Operator Console (Embedded UI :8080 & Angular :4200)"] --> GW["API Gateway (:8080)"]
    GW --> PC["platform-core (:8081)<br/>Identity, RBAC, Audit, Config, Notification, Connection Mgr"]
    GW --> ND["network-domain (:8082)<br/>Inventory, Topology, Telemetry, KPI, Alarms, Incidents, Health/SLA"]
    GW --> INT["intelligence (:8083)<br/>Features, Anomaly, Forecast, Model Gov, RCA, KG, Digital Twin, HACR, Policy"]
    GW --> OPS["operations (:8084)<br/>Approvals, Action Orchestrator, Verification, Rollback, Copilot, Reporting"]

    INT -. "Optional HTTP" .-> PY["ai-engine (:8090)<br/>Python Anomaly & Forecast Worker"]
    OPS -->|"Verify & Audit"| PC
    OPS -->|"Fresh KPIs & Incidents"| ND
    OPS -->|"Policy, HACR, Twin"| INT
    INT -->|"Topology, KPIs, Alarms"| ND
    ND -->|"Source Registration & Audit"| PC
    OPS -->|"Supported Adapters"| CTRL["External / Simulated Controllers<br/>Near-RT RIC (E2), SMO (O1), Non-RT RIC (A1), 5G Core"]
```

## Layer Mapping
1. **Layer 1 — Network & Infrastructure**: Simulated 5G NR gNB/CU/DU/RU/Cells, 5G Core (AMF/SMF/UPF), and extensible domain entity models for LTE, Transport, Cloud, and NTN.
2. **Layer 2 — External Management & Control**: Controller adapter contracts in `operations` (Near-RT RIC, SMO/O1, Core) with explicit capability discovery, read-only & dry-run modes.
3. **Layer 3 — ORBITAL Integration**: Connection Manager in `platform-core` + telemetry/topology ingestion adapters in `network-domain`.
4. **Layer 4 — Domain Services**: `platform-core` and `network-domain` owning canonical state, provenance, versioning, and service-boundary schemas.
5. **Layer 5 — Intelligence**: `intelligence` module + optional `ai-engine` Python worker providing anomaly detection, risk forecasting, RCA, Knowledge Graph, Digital Twin, HACR, and Intent/Policy evaluation.
6. **Layer 6 — Operations & Experience**: `operations` module (Approval, Orchestrator, Verification, Copilot, Reporting) + `gateway` embedded console + `frontend/` Angular workspace.

## Cross-Cutting Concerns
- **Correlation ID**: propagated via `X-Correlation-ID` across every request, inter-service call, event envelope, and audit record.
- **AuthN / AuthZ**: Argon2id password hashes, HS256 JWT access tokens with revocable session IDs (`jti`), server-side RBAC (`admin`, `approver`, `operator`, `viewer`).
- **Persistence Strategy**: Clean `Store` interfaces in each module with an embedded JSON-persisted store enabled by default for constrained dev hosts (~5.7 GB RAM), plus PostgreSQL schema SQL (`deploy/postgres/init.sql`) and Docker Compose profile for full infrastructure.
- **Provenance**: `data_origin` (`SIMULATED` | `LIVE`), `source_id`, `ingested_at`, and `confidence` carried on topology, KPI, alarm, RCA, and action records.
