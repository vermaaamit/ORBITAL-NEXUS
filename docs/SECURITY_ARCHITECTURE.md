# Security Architecture

## Authentication & Password Hashing
- Passwords hashed with **Argon2id** (`time=1`, `memory=64MB`, `threads=4`, `keyLen=32`, random 16-byte salt) using `golang.org/x/crypto/argon2`.
- Constant-time hash comparison via `crypto/subtle.ConstantTimeCompare`.
- Access tokens signed as **JWT HS256** (`JWT_SECRET` env var; generated randomly if omitted in dev with warning log) containing `sub`, `email`, `roles`, `jti`, `iat`, `exp`.
- Server-side session table enables immediate logout / revocation by `jti`.

## RBAC & Resource Authorization
| Role | Capabilities |
|---|---|
| `viewer` | Read-only dashboards, inventory, topology, KPIs, alarms, incidents, RCA, reports, Copilot Q&A |
| `operator` | All viewer rights + register telemetry/alarms, run RCA/Twin/HACR evaluations, create approval requests |
| `approver` | All operator rights + approve or reject pending recovery actions, trigger approved executions & rollbacks |
| `admin` | Full access including user management, Connection Manager secrets/TLS rotation, policy edits, audit export |

Network-changing actions are **always blocked server-side** unless backed by an `APPROVED`, unexpired approval record issued by an `approver` or `admin` role and passing policy checks.

## Connection Manager & Secret Hygiene
- Connections store `secret_ref` (e.g. `env://ORAN_RIC_TOKEN` or `vault://telecom/ric-cert`), **never plaintext passwords or private keys**.
- TLS certificate verification is enforced by default; disabling verification requires explicit dev-only opt-in and is audited.
- `scripts/gen-dev-certs.sh` generates ephemeral local TLS/mTLS dev certificates into `certs/` (gitignored).

## Gateway Hardening & Audit
- Security headers (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Content-Security-Policy`).
- Per-IP token-bucket rate limiter on the API Gateway.
- Immutable append-only audit trail recording actor, role, action, resource, outcome, correlation ID, timestamp, and `data_origin`.
