# ORBITAL-NEXUS — Product Vision & Principles

## Vision
Build a modular, secure, vendor-aware, AI-native telecom intelligence and operations platform that helps engineers understand:
1. **What is happening** (inventory, topology, telemetry, KPIs, alarms, incidents, health/SLA)
2. **Why it is happening** (evidence-based RCA correlated with topology, KPIs, alarms, and change history)
3. **What may happen next** (anomaly detection, degradation risk, traffic/capacity forecasting)
4. **Which safe corrective action should be considered** (Digital Twin evaluation, HACR ranked recommendations, policy checks, human approval, controller orchestration, and post-action verification)

## Non-Negotiable Principles
- **Intelligence first**: integrate with existing SMO, RIC, and OSS systems rather than duplicating telecom network functions.
- **Contract-first APIs**: OpenAPI 3.0 YAML + `oapi-codegen` with separated handwritten and generated code.
- **Vendor-neutral canonical models** with capability-aware adapters and explicit version tracking.
- **Human-in-the-loop approval** enforced server-side for all network-changing actions.
- **Evidence-based AI**: always distinguish *probable* from *confirmed*; attach input window, model version, confidence, and missing data.
- **No direct cross-service database access**: services interact solely via HTTP/OpenAPI clients or versioned events.
- **Data origin provenance**: every simulated record carries `data_origin: "SIMULATED"` and is visually distinguished from live data.
- **Secure by default**: Argon2id password hashing, JWT + revocable sessions, RBAC, secret references (never plaintext secrets in code/config), correlation IDs, and immutable audit records.
- **Complete one vertical workflow before expanding**: 5G NR cell degradation and controlled recovery is implemented end-to-end before adding LTE, transport, cloud, or NTN adapters.
