# Deployment Guide

## 1. Local Low-RAM Mode (Recommended for 5.7–8 GB Hosts)
Estimated RSS for all 5 Go binaries running together: **~80–160 MB total**.
```bash
make build
make run-all
# Open http://localhost:8080/
make demo
make stop-all
```
Optional Python AI sidecar (zero external packages required, ~25 MB RSS):
```bash
python3 ai-engine/app.py
```

## 2. Containerized Stack (`deploy/docker-compose.yml`)
Includes all 5 Go services, `ai-engine`, PostgreSQL 16 (with `deploy/postgres/init.sql`), Redis 7, and optional profile `full` for InfluxDB 2 and Kafka (KRaft).
```bash
cp .env.example .env   # review and replace dev secrets
make docker-up
# Include InfluxDB + Kafka on hosts with >= 12 GB RAM:
docker compose -f deploy/docker-compose.yml --profile full up -d
```

## 3. Kubernetes / Helm Skeleton
Chart templates live in `deploy/helm/orbital-nexus/` for deploying into a dedicated cluster namespace with ConfigMaps, Secret references, liveness/readiness probes, and rolling updates.

## Hardware Sizing Matrix
| Profile | RAM | CPU | Notes |
|---|---:|---:|---|
| Local embedded mode | 2–4 GB free | 2 cores | 5 Go services + embedded JSON store + optional Python sidecar |
| Compose core (Postgres + Redis) | 6–8 GB | 4 cores | Good for team dev |
| Compose full (+ InfluxDB + Kafka) | 12–16 GB | 4–6 cores | Recommended cloud dev VM |
| External 5G Lab (OAI / 5G-LENA / OSC RIC) | 16–32+ GB | 8+ cores | Run externally and connect via Connection Manager |
