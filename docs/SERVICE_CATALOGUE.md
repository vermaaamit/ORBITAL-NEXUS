# Service Catalogue (28 Logical Services → Bounded-Context Modules)

Per Section 9 of the Master Plan, the 28 logical domain services are grouped into 5 Go modules (plus an optional Python AI sidecar) to balance clear ownership with low local memory footprint.

| # | Logical Service | Owning Module | API Prefix (via Gateway) | Data Schema |
|---:|---|---|---|---|
| 1 | API Gateway | `services/gateway` | `/` | stateless |
| 2 | Identity & Access | `services/platform-core` | `/api/v1/auth`, `/api/v1/users` | `platform_core` |
| 3 | Connection Manager | `services/platform-core` | `/api/v1/connections` | `platform_core` |
| 4 | Configuration | `services/platform-core` | `/api/v1/config` | `platform_core` |
| 5 | Notification | `services/platform-core` | `/api/v1/notifications` | `platform_core` |
| 6 | Audit | `services/platform-core` | `/api/v1/audit` | `platform_core` |
| 7 | Observability | all modules | `/healthz`, `/readyz`, `/metrics` | Prometheus |
| 8 | Inventory | `services/network-domain` | `/api/v1/inventory` | `network_domain` |
| 9 | Topology | `services/network-domain` | `/api/v1/topology` | `network_domain` |
| 10 | Telemetry Ingestion | `services/network-domain` | `/api/v1/telemetry` | `network_domain` / InfluxDB |
| 11 | KPI | `services/network-domain` | `/api/v1/kpis` | `network_domain` / InfluxDB |
| 12 | Alarm | `services/network-domain` | `/api/v1/alarms` | `network_domain` |
| 13 | Incident | `services/network-domain` | `/api/v1/incidents` | `network_domain` |
| 14 | Health / SLA | `services/network-domain` | `/api/v1/health-sla` | `network_domain` |
| 15 | Feature Processing | `services/intelligence` | `/api/v1/features` | `intelligence` |
| 16 | Anomaly Detection | `services/intelligence` + `ai-engine` | `/api/v1/anomalies` | `intelligence` |
| 17 | Prediction | `services/intelligence` + `ai-engine` | `/api/v1/predictions` | `intelligence` |
| 18 | Model Governance | `services/intelligence` | `/api/v1/models` | `intelligence` |
| 19 | RCA | `services/intelligence` | `/api/v1/rca` | `intelligence` |
| 20 | Knowledge Graph | `services/intelligence` | `/api/v1/knowledge-graph` | `intelligence` |
| 21 | Digital Twin | `services/intelligence` | `/api/v1/digital-twin` | `intelligence` |
| 22 | HACR | `services/intelligence` | `/api/v1/hacr` | `intelligence` |
| 23 | Intent / Policy | `services/intelligence` | `/api/v1/policies`, `/api/v1/intents` | `intelligence` |
| 24 | Approval | `services/operations` | `/api/v1/approvals` | `operations` |
| 25 | Action Orchestrator | `services/operations` | `/api/v1/actions` | `operations` |
| 26 | Verification | `services/operations` | `/api/v1/verifications` | `operations` |
| 27 | Copilot | `services/operations` | `/api/v1/copilot` | `operations` |
| 28 | Reporting | `services/operations` | `/api/v1/reports` | `operations` |
