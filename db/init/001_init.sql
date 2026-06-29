-- AIOps CMDB PostgreSQL initialization.
-- This file is intentionally idempotent and can be run repeatedly.

BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS vector;

CREATE SCHEMA IF NOT EXISTS cmdb;

DO $$
BEGIN
  CREATE TYPE cmdb.asset_status AS ENUM ('active', 'inactive', 'maintenance', 'retired', 'unknown');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

DO $$
BEGIN
  CREATE TYPE cmdb.alert_level AS ENUM ('P1', 'P2', 'P3', 'P4', 'info');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

DO $$
BEGIN
  CREATE TYPE cmdb.alert_status AS ENUM ('firing', 'acknowledged', 'resolved', 'silenced');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

DO $$
BEGIN
  CREATE TYPE cmdb.task_status AS ENUM ('pending', 'running', 'succeeded', 'failed', 'cancelled');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

DO $$
BEGIN
  CREATE TYPE cmdb.idempotency_status AS ENUM ('processing', 'succeeded', 'failed');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

CREATE OR REPLACE FUNCTION cmdb.set_updated_at()
RETURNS trigger AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS cmdb.assets (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  source text NOT NULL DEFAULT 'manual',
  external_id text NOT NULL,
  type text NOT NULL,
  name text NOT NULL,
  environment text NOT NULL DEFAULT 'unknown',
  owner text,
  status cmdb.asset_status NOT NULL DEFAULT 'unknown',
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  version integer NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT assets_external_id_not_blank CHECK (btrim(external_id) <> ''),
  CONSTRAINT assets_type_not_blank CHECK (btrim(type) <> ''),
  CONSTRAINT assets_name_not_blank CHECK (btrim(name) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_assets_source_external_active
ON cmdb.assets (source, external_id)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_assets_type_env
ON cmdb.assets (type, environment)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_assets_owner
ON cmdb.assets (owner)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_assets_metadata_gin
ON cmdb.assets USING gin (metadata);

DROP TRIGGER IF EXISTS trg_assets_set_updated_at ON cmdb.assets;
CREATE TRIGGER trg_assets_set_updated_at
BEFORE UPDATE ON cmdb.assets
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.asset_relations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  source_asset_id uuid NOT NULL REFERENCES cmdb.assets(id) ON DELETE CASCADE,
  target_asset_id uuid NOT NULL REFERENCES cmdb.assets(id) ON DELETE CASCADE,
  relation_type text NOT NULL,
  weight numeric(10, 4) NOT NULL DEFAULT 1,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT asset_relations_type_not_blank CHECK (btrim(relation_type) <> ''),
  CONSTRAINT asset_relations_no_self_loop CHECK (source_asset_id <> target_asset_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_asset_relations_active
ON cmdb.asset_relations (source_asset_id, target_asset_id, relation_type)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_asset_relations_source
ON cmdb.asset_relations (source_asset_id)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_asset_relations_target
ON cmdb.asset_relations (target_asset_id)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_asset_relations_metadata_gin
ON cmdb.asset_relations USING gin (metadata);

DROP TRIGGER IF EXISTS trg_asset_relations_set_updated_at ON cmdb.asset_relations;
CREATE TRIGGER trg_asset_relations_set_updated_at
BEFORE UPDATE ON cmdb.asset_relations
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.asset_import_sources (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  source_key text NOT NULL,
  name text NOT NULL,
  kind text NOT NULL,
  status text NOT NULL DEFAULT 'pending',
  config jsonb NOT NULL DEFAULT '{}'::jsonb,
  last_sync_at timestamptz,
  asset_count integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT asset_import_sources_key_not_blank CHECK (btrim(source_key) <> ''),
  CONSTRAINT asset_import_sources_name_not_blank CHECK (btrim(name) <> ''),
  CONSTRAINT asset_import_sources_kind_not_blank CHECK (btrim(kind) <> ''),
  CONSTRAINT asset_import_sources_count_non_negative CHECK (asset_count >= 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_asset_import_sources_key_active
ON cmdb.asset_import_sources (source_key)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_asset_import_sources_kind_status
ON cmdb.asset_import_sources (kind, status)
WHERE deleted_at IS NULL;

DROP TRIGGER IF EXISTS trg_asset_import_sources_set_updated_at ON cmdb.asset_import_sources;
CREATE TRIGGER trg_asset_import_sources_set_updated_at
BEFORE UPDATE ON cmdb.asset_import_sources
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.asset_import_jobs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  source_id uuid REFERENCES cmdb.asset_import_sources(id) ON DELETE SET NULL,
  idempotency_key text,
  file_name text NOT NULL,
  status cmdb.task_status NOT NULL DEFAULT 'pending',
  total_count integer NOT NULL DEFAULT 0,
  created_count integer NOT NULL DEFAULT 0,
  updated_count integer NOT NULL DEFAULT 0,
  failed_count integer NOT NULL DEFAULT 0,
  raw_summary jsonb NOT NULL DEFAULT '{}'::jsonb,
  started_at timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT asset_import_jobs_file_name_not_blank CHECK (btrim(file_name) <> ''),
  CONSTRAINT asset_import_jobs_total_non_negative CHECK (total_count >= 0),
  CONSTRAINT asset_import_jobs_created_non_negative CHECK (created_count >= 0),
  CONSTRAINT asset_import_jobs_updated_non_negative CHECK (updated_count >= 0),
  CONSTRAINT asset_import_jobs_failed_non_negative CHECK (failed_count >= 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_asset_import_jobs_idempotency
ON cmdb.asset_import_jobs (idempotency_key)
WHERE idempotency_key IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_asset_import_jobs_source_started
ON cmdb.asset_import_jobs (source_id, started_at DESC);

DROP TRIGGER IF EXISTS trg_asset_import_jobs_set_updated_at ON cmdb.asset_import_jobs;
CREATE TRIGGER trg_asset_import_jobs_set_updated_at
BEFORE UPDATE ON cmdb.asset_import_jobs
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.asset_import_errors (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id uuid NOT NULL REFERENCES cmdb.asset_import_jobs(id) ON DELETE CASCADE,
  row_number integer NOT NULL,
  field_name text,
  message text NOT NULL,
  raw_row jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT asset_import_errors_row_positive CHECK (row_number > 0),
  CONSTRAINT asset_import_errors_message_not_blank CHECK (btrim(message) <> '')
);

CREATE INDEX IF NOT EXISTS idx_asset_import_errors_job
ON cmdb.asset_import_errors (job_id, row_number);

CREATE TABLE IF NOT EXISTS cmdb.alerts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  source text NOT NULL,
  fingerprint text NOT NULL,
  level cmdb.alert_level NOT NULL,
  title text NOT NULL,
  asset_id uuid REFERENCES cmdb.assets(id) ON DELETE SET NULL,
  app_name text,
  status cmdb.alert_status NOT NULL DEFAULT 'firing',
  repeat_count integer NOT NULL DEFAULT 1,
  labels jsonb NOT NULL DEFAULT '{}'::jsonb,
  raw_payload jsonb NOT NULL DEFAULT '{}'::jsonb,
  first_seen_at timestamptz NOT NULL DEFAULT now(),
  last_seen_at timestamptz NOT NULL DEFAULT now(),
  resolved_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT alerts_source_not_blank CHECK (btrim(source) <> ''),
  CONSTRAINT alerts_fingerprint_not_blank CHECK (btrim(fingerprint) <> ''),
  CONSTRAINT alerts_title_not_blank CHECK (btrim(title) <> ''),
  CONSTRAINT alerts_repeat_count_positive CHECK (repeat_count > 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_alerts_active_fingerprint
ON cmdb.alerts (fingerprint)
WHERE status IN ('firing', 'acknowledged', 'silenced');

CREATE INDEX IF NOT EXISTS idx_alerts_status_level
ON cmdb.alerts (status, level, last_seen_at DESC);

CREATE INDEX IF NOT EXISTS idx_alerts_asset_id
ON cmdb.alerts (asset_id);

CREATE INDEX IF NOT EXISTS idx_alerts_labels_gin
ON cmdb.alerts USING gin (labels);

CREATE INDEX IF NOT EXISTS idx_alerts_raw_payload_gin
ON cmdb.alerts USING gin (raw_payload);

DROP TRIGGER IF EXISTS trg_alerts_set_updated_at ON cmdb.alerts;
CREATE TRIGGER trg_alerts_set_updated_at
BEFORE UPDATE ON cmdb.alerts
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.changes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  external_id text,
  title text NOT NULL,
  asset_id uuid REFERENCES cmdb.assets(id) ON DELETE SET NULL,
  app_name text,
  operator text,
  change_type text NOT NULL DEFAULT 'unknown',
  status text NOT NULL DEFAULT 'unknown',
  started_at timestamptz,
  ended_at timestamptz,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT changes_title_not_blank CHECK (btrim(title) <> ''),
  CONSTRAINT changes_type_not_blank CHECK (btrim(change_type) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_changes_external_id
ON cmdb.changes (external_id)
WHERE external_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_changes_asset_id
ON cmdb.changes (asset_id);

CREATE INDEX IF NOT EXISTS idx_changes_app_time
ON cmdb.changes (app_name, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_changes_metadata_gin
ON cmdb.changes USING gin (metadata);

DROP TRIGGER IF EXISTS trg_changes_set_updated_at ON cmdb.changes;
CREATE TRIGGER trg_changes_set_updated_at
BEFORE UPDATE ON cmdb.changes
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.knowledge_docs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  source text NOT NULL DEFAULT 'manual',
  external_id text,
  type text NOT NULL,
  title text NOT NULL,
  content text NOT NULL,
  tags text[] NOT NULL DEFAULT ARRAY[]::text[],
  related_asset_id uuid REFERENCES cmdb.assets(id) ON DELETE SET NULL,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  indexed_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT knowledge_docs_type_not_blank CHECK (btrim(type) <> ''),
  CONSTRAINT knowledge_docs_title_not_blank CHECK (btrim(title) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_knowledge_docs_source_external_active
ON cmdb.knowledge_docs (source, external_id)
WHERE external_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_knowledge_docs_type
ON cmdb.knowledge_docs (type)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_knowledge_docs_tags_gin
ON cmdb.knowledge_docs USING gin (tags);

CREATE INDEX IF NOT EXISTS idx_knowledge_docs_metadata_gin
ON cmdb.knowledge_docs USING gin (metadata);

DROP TRIGGER IF EXISTS trg_knowledge_docs_set_updated_at ON cmdb.knowledge_docs;
CREATE TRIGGER trg_knowledge_docs_set_updated_at
BEFORE UPDATE ON cmdb.knowledge_docs
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.knowledge_doc_chunks (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  doc_id uuid NOT NULL REFERENCES cmdb.knowledge_docs(id) ON DELETE CASCADE,
  chunk_index integer NOT NULL,
  chunk_text text NOT NULL,
  embedding vector(1024),
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT knowledge_doc_chunks_index_non_negative CHECK (chunk_index >= 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_knowledge_doc_chunks_doc_index
ON cmdb.knowledge_doc_chunks (doc_id, chunk_index);

CREATE INDEX IF NOT EXISTS idx_knowledge_doc_chunks_doc_id
ON cmdb.knowledge_doc_chunks (doc_id);

CREATE INDEX IF NOT EXISTS idx_knowledge_doc_chunks_embedding
ON cmdb.knowledge_doc_chunks USING ivfflat (embedding vector_cosine_ops)
WHERE embedding IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_knowledge_doc_chunks_metadata_gin
ON cmdb.knowledge_doc_chunks USING gin (metadata);

DROP TRIGGER IF EXISTS trg_knowledge_doc_chunks_set_updated_at ON cmdb.knowledge_doc_chunks;
CREATE TRIGGER trg_knowledge_doc_chunks_set_updated_at
BEFORE UPDATE ON cmdb.knowledge_doc_chunks
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.diagnosis_tasks (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  alert_id uuid REFERENCES cmdb.alerts(id) ON DELETE SET NULL,
  context_hash text NOT NULL,
  model text NOT NULL,
  prompt_version text NOT NULL DEFAULT 'v1',
  status cmdb.task_status NOT NULL DEFAULT 'pending',
  request_payload jsonb NOT NULL DEFAULT '{}'::jsonb,
  error_message text,
  started_at timestamptz,
  finished_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT diagnosis_tasks_context_hash_not_blank CHECK (btrim(context_hash) <> ''),
  CONSTRAINT diagnosis_tasks_model_not_blank CHECK (btrim(model) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_diagnosis_tasks_context
ON cmdb.diagnosis_tasks (alert_id, context_hash, model, prompt_version);

CREATE INDEX IF NOT EXISTS idx_diagnosis_tasks_status_created
ON cmdb.diagnosis_tasks (status, created_at);

DROP TRIGGER IF EXISTS trg_diagnosis_tasks_set_updated_at ON cmdb.diagnosis_tasks;
CREATE TRIGGER trg_diagnosis_tasks_set_updated_at
BEFORE UPDATE ON cmdb.diagnosis_tasks
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.diagnoses (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  task_id uuid REFERENCES cmdb.diagnosis_tasks(id) ON DELETE SET NULL,
  alert_id uuid REFERENCES cmdb.alerts(id) ON DELETE SET NULL,
  model text NOT NULL,
  context_hash text NOT NULL,
  prompt_version text NOT NULL DEFAULT 'v1',
  context_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
  result_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  confidence text,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT diagnoses_model_not_blank CHECK (btrim(model) <> ''),
  CONSTRAINT diagnoses_context_hash_not_blank CHECK (btrim(context_hash) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_diagnoses_context
ON cmdb.diagnoses (alert_id, context_hash, model, prompt_version);

CREATE INDEX IF NOT EXISTS idx_diagnoses_alert_created
ON cmdb.diagnoses (alert_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_diagnoses_result_json_gin
ON cmdb.diagnoses USING gin (result_json);

CREATE TABLE IF NOT EXISTS cmdb.model_settings (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  provider text NOT NULL DEFAULT 'vllm',
  name text NOT NULL,
  base_url text NOT NULL,
  model text NOT NULL,
  api_key_ref text,
  temperature numeric(4, 3) NOT NULL DEFAULT 0.2,
  max_tokens integer NOT NULL DEFAULT 4096,
  timeout_seconds integer NOT NULL DEFAULT 120,
  stream_enabled boolean NOT NULL DEFAULT true,
  is_default boolean NOT NULL DEFAULT false,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT model_settings_name_not_blank CHECK (btrim(name) <> ''),
  CONSTRAINT model_settings_base_url_not_blank CHECK (btrim(base_url) <> ''),
  CONSTRAINT model_settings_model_not_blank CHECK (btrim(model) <> ''),
  CONSTRAINT model_settings_temperature_range CHECK (temperature >= 0 AND temperature <= 2),
  CONSTRAINT model_settings_max_tokens_positive CHECK (max_tokens > 0),
  CONSTRAINT model_settings_timeout_positive CHECK (timeout_seconds > 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_model_settings_provider_name
ON cmdb.model_settings (provider, name);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_model_settings_default
ON cmdb.model_settings (is_default)
WHERE is_default IS TRUE;

DROP TRIGGER IF EXISTS trg_model_settings_set_updated_at ON cmdb.model_settings;
CREATE TRIGGER trg_model_settings_set_updated_at
BEFORE UPDATE ON cmdb.model_settings
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.cloud_accounts (
  id text PRIMARY KEY,
  provider text NOT NULL,
  name text NOT NULL,
  folder_id text NOT NULL,
  access_key_id text NOT NULL,
  access_key_secret text NOT NULL,
  default_region text NOT NULL DEFAULT 'all-regions',
  status text NOT NULL DEFAULT 'saved',
  last_sync_at timestamptz,
  last_sync_summary text,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT cloud_accounts_provider_not_blank CHECK (btrim(provider) <> ''),
  CONSTRAINT cloud_accounts_name_not_blank CHECK (btrim(name) <> ''),
  CONSTRAINT cloud_accounts_folder_id_not_blank CHECK (btrim(folder_id) <> ''),
  CONSTRAINT cloud_accounts_access_key_id_not_blank CHECK (btrim(access_key_id) <> ''),
  CONSTRAINT cloud_accounts_access_key_secret_not_blank CHECK (btrim(access_key_secret) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_cloud_accounts_provider_access_key_active
ON cmdb.cloud_accounts (provider, access_key_id)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_cloud_accounts_provider
ON cmdb.cloud_accounts (provider, updated_at DESC)
WHERE deleted_at IS NULL;

DROP TRIGGER IF EXISTS trg_cloud_accounts_set_updated_at ON cmdb.cloud_accounts;
CREATE TRIGGER trg_cloud_accounts_set_updated_at
BEFORE UPDATE ON cmdb.cloud_accounts
FOR EACH ROW
EXECUTE FUNCTION cmdb.set_updated_at();

CREATE TABLE IF NOT EXISTS cmdb.cloud_resource_snapshots (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  provider text NOT NULL,
  account_id text NOT NULL,
  resource_type text NOT NULL,
  resource_id text NOT NULL,
  name text NOT NULL,
  region text NOT NULL DEFAULT 'unknown',
  raw_status text NOT NULL DEFAULT 'unknown',
  raw_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  synced_at timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT cloud_resource_provider_not_blank CHECK (btrim(provider) <> ''),
  CONSTRAINT cloud_resource_account_not_blank CHECK (btrim(account_id) <> ''),
  CONSTRAINT cloud_resource_type_not_blank CHECK (btrim(resource_type) <> ''),
  CONSTRAINT cloud_resource_id_not_blank CHECK (btrim(resource_id) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_cloud_resource_current
ON cmdb.cloud_resource_snapshots (provider, account_id, resource_type, resource_id);

CREATE INDEX IF NOT EXISTS idx_cloud_resource_account
ON cmdb.cloud_resource_snapshots (provider, account_id, synced_at DESC);

CREATE TABLE IF NOT EXISTS cmdb.cloud_sync_jobs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  provider text NOT NULL,
  account_id text NOT NULL,
  status text NOT NULL,
  resource_count integer NOT NULL DEFAULT 0,
  created_count integer NOT NULL DEFAULT 0,
  updated_count integer NOT NULL DEFAULT 0,
  failed_count integer NOT NULL DEFAULT 0,
  error_message text,
  started_at timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_cloud_sync_jobs_account
ON cmdb.cloud_sync_jobs (provider, account_id, started_at DESC);

INSERT INTO cmdb.model_settings (
  provider,
  name,
  base_url,
  model,
  temperature,
  max_tokens,
  timeout_seconds,
  stream_enabled
)
VALUES (
  'vllm',
  'local-qwq-32b',
  'http://localhost:8000/v1',
  'qwq-32b',
  0.2,
  4096,
  120,
  true
)
ON CONFLICT (provider, name)
DO UPDATE SET
  base_url = EXCLUDED.base_url,
  model = EXCLUDED.model,
  temperature = EXCLUDED.temperature,
  max_tokens = EXCLUDED.max_tokens,
  timeout_seconds = EXCLUDED.timeout_seconds,
  stream_enabled = EXCLUDED.stream_enabled,
  updated_at = now();

UPDATE cmdb.model_settings
SET is_default = true,
    updated_at = now()
WHERE provider = 'vllm'
  AND name = 'local-qwq-32b'
  AND NOT EXISTS (
    SELECT 1
    FROM cmdb.model_settings
    WHERE is_default IS TRUE
  );

CREATE TABLE IF NOT EXISTS cmdb.idempotency_keys (
  key text PRIMARY KEY,
  request_hash text NOT NULL,
  status cmdb.idempotency_status NOT NULL DEFAULT 'processing',
  response_code integer,
  response_body jsonb,
  error_message text,
  locked_until timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz,
  CONSTRAINT idempotency_keys_key_not_blank CHECK (btrim(key) <> ''),
  CONSTRAINT idempotency_keys_request_hash_not_blank CHECK (btrim(request_hash) <> '')
);

CREATE INDEX IF NOT EXISTS idx_idempotency_keys_status_locked
ON cmdb.idempotency_keys (status, locked_until);

CREATE TABLE IF NOT EXISTS cmdb.audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  actor text,
  action text NOT NULL,
  resource_type text NOT NULL,
  resource_id uuid,
  request_id text,
  idempotency_key text,
  before_data jsonb,
  after_data jsonb,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT audit_logs_action_not_blank CHECK (btrim(action) <> ''),
  CONSTRAINT audit_logs_resource_type_not_blank CHECK (btrim(resource_type) <> '')
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_resource
ON cmdb.audit_logs (resource_type, resource_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_audit_logs_actor_created
ON cmdb.audit_logs (actor, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_audit_logs_request_id
ON cmdb.audit_logs (request_id)
WHERE request_id IS NOT NULL;

COMMIT;
