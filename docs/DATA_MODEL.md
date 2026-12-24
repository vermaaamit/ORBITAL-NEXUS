# Data Model & Persistence Ownership

## Ownership Rules
- One PostgreSQL cluster hosts separate schemas per bounded-context module (`platform_core`, `network_domain`, `intelligence`, `operations`).
- Cross-module reads/writes go strictly through OpenAPI HTTP clients or versioned events — never direct SQL joins across schemas.
- InfluxDB stores high-volume time-series telemetry measurements (`ran_cell_kpi`, `rf_measurement`, `core_nf_kpi`).
- Redis stores ephemeral rate-limit buckets, session revocation caches, and short-lived coordination locks.
- Knowledge Graph starts as relational entity/relationship tables in PostgreSQL (`intelligence.kg_edges`).

## Embedded Dev Store (Default for Low-RAM Hosts)
Each module defines a Go `store.Store` interface with a default JSON-file-backed thread-safe in-memory implementation (`DATA_DIR/<module>.json`) so developers on 5.7–8 GB laptops can run the full platform with zero external database RAM overhead. Setting `STORE_MODE=postgres` selects the PostgreSQL DSN configuration path (`deploy/postgres/init.sql` contains the full DDL).

## Core Canonical Entities
- **Platform Core**: `User`, `Role`, `Session`, `ConnectionProfile` (stores `secret_ref`, never plaintext), `ConfigSetting`, `Notification`, `AuditEntry`.
- **Network Domain**: `NetworkElement` (`SITE`, `GNB`, `CU`, `DU`, `RU`, `CELL`, `AMF`, `SMF`, `UPF`, `SLICE`, `ROUTER`, `SATELLITE`, `GATEWAY`), `TopologyLink`, `TopologyEdge` (`CONTAINS`, `CONNECTS_TO`, `HOSTED_ON`, `DEPENDS_ON`, `SERVES`, `NEIGHBOR_OF`, `MANAGED_BY`, `CONTROLLED_BY`), `TopologyVersion`, `KPISample`, `KPIDefinition`, `Alarm`, `Incident`, `HealthSnapshot`.
- **Intelligence**: `FeatureVector`, `AnomalyRecord`, `ForecastRecord`, `ModelRecord`, `RCAReport`, `KGEdge`, `TwinSnapshot`, `TwinScenarioResult`, `HACRRecommendation`, `PolicyRule`, `IntentRecord`.
- **Operations**: `ApprovalRequest`, `ActionExecution`, `ControllerAdapterStatus`, `VerificationResult`, `CopilotQueryRecord`, `OperationalReport`.
