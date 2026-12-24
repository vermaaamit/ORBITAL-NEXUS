# API Standards & Code Generation

## OpenAPI 3.0 & Section 14 Exact Go Module Layout
Every Go module under `services/<module_name>/` strictly uses the owner's mandated structure:

```text
<module_name>/
├── api/                 # Generated server & model code (DO NOT EDIT)
├── build/               # Dockerfile and build files
├── client/              # Generated HTTP client code (DO NOT EDIT)
├── cmd/
│   └── <module_name>-server/
│       └── main.go      # Dependency wiring, config, server startup
├── dto/                 # Inter-module client connection config & DTOs (no plaintext secrets)
├── entities/            # Domain, persistence, and response structures
├── gogeneratorspecs/    # Exactly 3 oapi-codegen config files:
│   ├── <module_name>_settings_server.yaml
│   ├── <module_name>_settings_type.yaml
│   └── <module_name>_settings_client.yaml
├── handlers/            # Strict Echo handlers, validation, authz checks
├── services/            # Business logic and domain rules
├── spec/
│   ├── <module_name>_server.yaml
│   └── <module_name>_client.yaml
├── store/               # Persistence interfaces & implementations
└── utils/               # Config, logging, correlation ID, crypto, errors
```

## oapi-codegen Settings
- `*_settings_server.yaml` → `api/<module_name>-server.gen.go` (`package: api`, `generate: echo-server, strict-server, embedded-spec`)
- `*_settings_type.yaml` → `api/<module_name>-types.gen.go` (`package: api`, `generate: models`)
- `*_settings_client.yaml` → `client/<module_name>-client.gen.go` (`package: client`, `generate: client, models`)

Regenerate all modules after editing any spec with:
```bash
make generate
```

## Standard Conventions
- **URL prefix**: `/api/v1/...` for domain APIs; `/healthz`, `/readyz`, `/metrics` for probes and observability.
- **Correlation ID**: `X-Correlation-ID` header accepted on ingress or generated as UUIDv4, echoed on responses, forwarded downstream.
- **Error Envelope**: `{ "error": { "code": "...", "message": "...", "correlation_id": "...", "details": {...} } }`.
- **Timestamps**: RFC 3339 UTC.
- **Data Provenance**: Every telemetry, topology, alarm, RCA, twin, and action record exposes `data_origin` (`SIMULATED` or `LIVE`).
