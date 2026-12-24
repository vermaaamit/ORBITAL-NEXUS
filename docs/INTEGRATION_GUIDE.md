# Integration Guide (O-RAN, SMO, RIC, 5G Core)

## Rules of Engagement (Section 12)
- ORBITAL-NEXUS **never** sends arbitrary raw commands directly to a gNB or RU.
- Near-RT control belongs in a **Near-RT RIC** over **E2**; management/CM actions belong in **SMO / Element Manager** over **O1**; policy/enrichment flows traverse **A1**.
- Ordinary Go backend services do not claim millisecond RAN control loop guarantees.
- Integrations always follow: **discover capabilities → record versions → read-only telemetry → recommendation → policy + human approval → controlled execution → fresh telemetry verification**.

## Built-in Controller Adapters (`services/operations/services/adapters.go`)
| Adapter | Interface | Supported Modes | Default Status |
|---|---|---|---|
| `sim-near-rt-ric` | E2 / simulated A1-E2 bridge | `read-only`, `dry-run`, `execute`, `rollback` | `SIMULATED` |
| `sim-smo-o1` | O1 / simulated NETCONF/YANG CM | `read-only`, `dry-run`, `execute`, `rollback` | `SIMULATED` |
| `sim-5g-core` | SBI / simulated OAM API | `read-only`, `dry-run` | `SIMULATED` |
| `sim-transport` | gNMI / REST stub | `read-only` | `SIMULATED` |

Each adapter returns structured execution metadata (`adapter_id`, `interface`, `controller_version`, `dry_run`, `idempotency_key`, `data_origin: "SIMULATED"`). Live vendor adapters plug into the same `ControllerAdapter` interface without altering orchestration, policy, approval, or verification logic.
