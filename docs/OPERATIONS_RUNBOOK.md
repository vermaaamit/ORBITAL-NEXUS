# Operations Runbook

## Health Checks
- Gateway aggregate health: `GET http://localhost:8080/healthz`
- Individual services: `:8081/healthz`, `:8082/healthz`, `:8083/healthz`, `:8084/healthz`
- Readiness: `GET /readyz` on each service
- Metrics: `GET /metrics` (Prometheus text exposition format) on each service

## Logs & PIDs (Local Mode)
- PIDs stored in `.pids/<module>.pid`
- Logs written to `logs/<module>.log` (JSON structured logs with `correlation_id`)
- Runtime data snapshots stored in `data/<module>.json`

## Backup & Restore
- Embedded mode: stop services (`make stop-all`), archive `data/`, restart.
- PostgreSQL mode: `pg_dump -Fc` per schema (`platform_core`, `network_domain`, `intelligence`, `operations`).

## Troubleshooting Failed Recovery Workflows
1. Check `GET /api/v1/actions/{id}` for execution state, `dry_run`, and controller error.
2. Check `GET /api/v1/verifications` for post-action KPI deltas (`RECOVERED`, `PARTIALLY_RECOVERED`, `NOT_RECOVERED`, `INCONCLUSIVE`).
3. Check `GET /api/v1/audit` filtered by `correlation_id` to trace the full decision chain.
4. If verification fails, trigger rollback (approver/admin role): `POST /api/v1/actions/{id}/rollback`.
