-- ORBITAL-NEXUS PostgreSQL schema-per-service ownership baseline (Section 8)
-- One cluster hosts isolated schemas. No direct cross-schema joins permitted.

CREATE SCHEMA IF NOT EXISTS platform_core;
CREATE SCHEMA IF NOT EXISTS network_domain;
CREATE SCHEMA IF NOT EXISTS intelligence;
CREATE SCHEMA IF NOT EXISTS operations;

-- platform_core
CREATE TABLE IF NOT EXISTS platform_core.users (
  id TEXT PRIMARY KEY,
  email TEXT UNIQUE NOT NULL,
  full_name TEXT NOT NULL,
  password_hash TEXT NOT NULL,
  roles JSONB NOT NULL,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS platform_core.connections (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  vendor TEXT,
  domain_type TEXT NOT NULL,
  protocol TEXT NOT NULL,
  endpoint TEXT NOT NULL,
  port INTEGER NOT NULL,
  auth_type TEXT NOT NULL,
  secret_ref TEXT NOT NULL,
  tls_verify BOOLEAN NOT NULL DEFAULT TRUE,
  status TEXT NOT NULL,
  version TEXT,
  capabilities JSONB NOT NULL DEFAULT '[]'::jsonb,
  data_origin TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS platform_core.audit_log (
  id TEXT PRIMARY KEY,
  actor TEXT NOT NULL,
  roles JSONB NOT NULL DEFAULT '[]'::jsonb,
  action TEXT NOT NULL,
  resource_type TEXT NOT NULL,
  resource_id TEXT NOT NULL,
  outcome TEXT NOT NULL,
  details TEXT,
  correlation_id TEXT NOT NULL,
  source_service TEXT NOT NULL,
  data_origin TEXT NOT NULL,
  timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- network_domain
CREATE TABLE IF NOT EXISTS network_domain.elements (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  element_type TEXT NOT NULL,
  domain TEXT NOT NULL,
  vendor TEXT,
  model TEXT,
  sw_version TEXT,
  site_id TEXT,
  status TEXT NOT NULL,
  source_id TEXT,
  data_origin TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS network_domain.topology_edges (
  id TEXT PRIMARY KEY,
  source_id TEXT NOT NULL,
  target_id TEXT NOT NULL,
  relationship TEXT NOT NULL,
  provenance TEXT NOT NULL,
  confidence DOUBLE PRECISION NOT NULL,
  conflict_flag BOOLEAN NOT NULL DEFAULT FALSE,
  version INTEGER NOT NULL,
  data_origin TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS network_domain.alarms (
  id TEXT PRIMARY KEY,
  element_id TEXT NOT NULL,
  severity TEXT NOT NULL,
  code TEXT NOT NULL,
  summary TEXT NOT NULL,
  status TEXT NOT NULL,
  occurrence_count INTEGER NOT NULL DEFAULT 1,
  correlated_incident_id TEXT,
  data_origin TEXT NOT NULL,
  first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS network_domain.incidents (
  id TEXT PRIMARY KEY,
  element_id TEXT NOT NULL,
  severity TEXT NOT NULL,
  status TEXT NOT NULL,
  summary TEXT NOT NULL,
  evidence JSONB NOT NULL DEFAULT '[]'::jsonb,
  alarm_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
  data_origin TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- intelligence
CREATE TABLE IF NOT EXISTS intelligence.rca_reports (
  id TEXT PRIMARY KEY,
  element_id TEXT NOT NULL,
  status TEXT NOT NULL,
  probable_causes JSONB NOT NULL,
  missing_information JSONB NOT NULL,
  affected_services JSONB NOT NULL,
  model_version TEXT NOT NULL,
  data_origin TEXT NOT NULL,
  evaluated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS intelligence.policies (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  effect TEXT NOT NULL,
  domain TEXT,
  max_prb_delta_pct DOUBLE PRECISION NOT NULL,
  require_approval BOOLEAN NOT NULL DEFAULT TRUE,
  enabled BOOLEAN NOT NULL DEFAULT TRUE,
  description TEXT
);

-- operations
CREATE TABLE IF NOT EXISTS operations.approvals (
  id TEXT PRIMARY KEY,
  element_id TEXT NOT NULL,
  incident_id TEXT,
  action_type TEXT NOT NULL,
  controller_id TEXT NOT NULL,
  prb_delta_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
  status TEXT NOT NULL,
  requested_by TEXT NOT NULL,
  decided_by TEXT,
  policy_allowed BOOLEAN NOT NULL,
  policy_reason TEXT,
  expires_at TIMESTAMPTZ NOT NULL,
  data_origin TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS operations.actions (
  id TEXT PRIMARY KEY,
  approval_id TEXT NOT NULL,
  incident_id TEXT,
  element_id TEXT NOT NULL,
  action_type TEXT NOT NULL,
  controller_id TEXT NOT NULL,
  status TEXT NOT NULL,
  dry_run BOOLEAN NOT NULL DEFAULT FALSE,
  idempotency_key TEXT,
  controller_response TEXT,
  verification_outcome TEXT,
  data_origin TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
