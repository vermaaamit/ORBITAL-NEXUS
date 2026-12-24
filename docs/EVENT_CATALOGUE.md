# Event Catalogue

Kafka acts as asynchronous event transport (never the authoritative database). In embedded low-RAM dev mode, an in-process async event log mirrors the exact envelope format below and persists event records for inspection/replay.

## Standard Event Envelope
```json
{
  "event_id": "uuid-v4",
  "type": "network.alarm.raised",
  "version": "1.0",
  "timestamp": "2026-12-24T10:30:00Z",
  "source": "network-domain",
  "correlation_id": "uuid-v4",
  "data_origin": "SIMULATED",
  "payload": {}
}
```

## Topics
| Topic | Producer | Consumers | Purpose |
|---|---|---|---|
| `orbital.connection.updated.v1` | `platform-core` | `network-domain`, `operations` | Source registered, rotated, or revoked |
| `orbital.topology.changed.v1` | `network-domain` | `intelligence`, `operations` | Versioned node/link/relationship delta |
| `orbital.telemetry.ingested.v1` | `network-domain` | `intelligence` | Normalized KPI batch ingested |
| `orbital.alarm.raised.v1` | `network-domain` | `intelligence`, `platform-core` | Normalized/correlated alarm opened or cleared |
| `orbital.incident.updated.v1` | `network-domain`, `operations` | `intelligence`, `platform-core` | Incident lifecycle transition |
| `orbital.intelligence.rca.v1` | `intelligence` | `operations`, `platform-core` | Evidence-based RCA published |
| `orbital.operations.approval.v1` | `operations` | `platform-core` | Approval requested, approved, rejected, or expired |
| `orbital.operations.action.v1` | `operations` | `network-domain`, `platform-core` | Action executed, verified, or rolled back |
| `orbital.audit.recorded.v1` | all modules | `platform-core` | Immutable audit trail entry |

No secrets, passwords, private keys, or unnecessary PII may ever be placed in event payloads.
