package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"aiops-cmdb/services/api-go/internal/domain"
)

type CloudResourceStore struct {
	db *sql.DB
}

type CloudSyncResult struct {
	Created int
	Updated int
	Failed  int
}

func NewCloudResourceStore(db *sql.DB) *CloudResourceStore {
	return &CloudResourceStore{db: db}
}

func (s *CloudResourceStore) EnsureSchema(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("database is not configured")
	}
	_, err := s.db.ExecContext(ctx, `
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE SCHEMA IF NOT EXISTS cmdb;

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
`)
	return err
}

func (s *CloudResourceStore) SaveCloudResources(ctx context.Context, account domain.CloudAccount, resources []domain.CloudResource) (CloudSyncResult, error) {
	if s == nil || s.db == nil {
		return CloudSyncResult{}, errors.New("database is not configured")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CloudSyncResult{}, err
	}
	defer tx.Rollback()

	var jobID string
	if err := tx.QueryRowContext(ctx, `
INSERT INTO cmdb.cloud_sync_jobs (provider, account_id, status, resource_count)
VALUES ($1, $2, 'running', $3)
RETURNING id::text
`, account.Provider, account.ID, len(resources)).Scan(&jobID); err != nil {
		return CloudSyncResult{}, err
	}

	result := CloudSyncResult{}
	for _, resource := range resources {
		resource.Provider = firstNonBlank(resource.Provider, account.Provider)
		resource.AccountID = account.ID
		created, err := saveCloudResource(ctx, tx, account, resource)
		if err != nil {
			result.Failed++
			continue
		}
		if created {
			result.Created++
		} else {
			result.Updated++
		}
	}

	status := "succeeded"
	if result.Failed > 0 {
		status = "failed"
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE cmdb.cloud_sync_jobs
SET status = $2,
    created_count = $3,
    updated_count = $4,
    failed_count = $5,
    finished_at = now()
WHERE id = $1::uuid
`, jobID, status, result.Created, result.Updated, result.Failed); err != nil {
		return CloudSyncResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return CloudSyncResult{}, err
	}
	return result, nil
}

func saveCloudResource(ctx context.Context, tx *sql.Tx, account domain.CloudAccount, resource domain.CloudResource) (bool, error) {
	if strings.TrimSpace(resource.ResourceID) == "" {
		return false, errors.New("resource id is required")
	}
	rawJSON, err := json.Marshal(resource.Raw)
	if err != nil {
		return false, err
	}
	var created bool
	if err := tx.QueryRowContext(ctx, `
INSERT INTO cmdb.cloud_resource_snapshots (
  provider, account_id, resource_type, resource_id, name, region, raw_status, raw_json, synced_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, now())
ON CONFLICT (provider, account_id, resource_type, resource_id)
DO UPDATE SET
  name = EXCLUDED.name,
  region = EXCLUDED.region,
  raw_status = EXCLUDED.raw_status,
  raw_json = EXCLUDED.raw_json,
  synced_at = now(),
  updated_at = now()
RETURNING (xmax = 0)
`, account.Provider, account.ID, resource.ResourceType, resource.ResourceID, resource.Name, firstNonBlank(resource.Region, "unknown"), firstNonBlank(resource.RawStatus, "unknown"), string(rawJSON)).Scan(&created); err != nil {
		return false, err
	}

	metadata := map[string]any{
		"provider":     account.Provider,
		"accountId":    account.ID,
		"accountName":  account.Name,
		"resourceType": resource.ResourceType,
		"resourceId":   resource.ResourceID,
		"region":       resource.Region,
		"ip":           resource.IP,
		"rawStatus":    resource.RawStatus,
		"raw":          resource.Raw,
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return false, err
	}
	externalID := cloudExternalID(account, resource)
	_, err = tx.ExecContext(ctx, `
INSERT INTO cmdb.assets (
  source, external_id, type, name, environment, owner, status, metadata
)
VALUES ($1, $2, $3, $4, 'prod', '云账号同步', $5::cmdb.asset_status, $6::jsonb)
ON CONFLICT (source, external_id) WHERE deleted_at IS NULL
DO UPDATE SET
  type = EXCLUDED.type,
  name = EXCLUDED.name,
  status = EXCLUDED.status,
  metadata = cmdb.assets.metadata || EXCLUDED.metadata,
  version = cmdb.assets.version + 1,
  updated_at = now()
`, account.Provider, externalID, resource.ResourceType, resource.Name, cloudDBStatus(resource.RawStatus), string(metadataJSON))
	return created, err
}

func (s *CloudResourceStore) CloudAssets(ctx context.Context) ([]domain.AssetInventoryItem, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("database is not configured")
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT source, external_id, type, name, environment, COALESCE(owner, ''), status::text,
       COALESCE(metadata->>'accountId', ''),
       COALESCE(metadata->>'region', ''),
       COALESCE(metadata->>'ip', ''),
       COALESCE(metadata->>'rawStatus', '')
FROM cmdb.assets
WHERE source IN ('aliyun')
  AND deleted_at IS NULL
ORDER BY updated_at DESC, name ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.AssetInventoryItem, 0)
	for rows.Next() {
		var provider, externalID, assetType, name, environment, owner, dbStatus, accountID, region, ip, rawStatus string
		if err := rows.Scan(&provider, &externalID, &assetType, &name, &environment, &owner, &dbStatus, &accountID, &region, &ip, &rawStatus); err != nil {
			return nil, err
		}
		items = append(items, domain.AssetInventoryItem{
			ID:          provider + "-" + shortCloudHash(externalID),
			FolderID:    cloudResourceFolderID(accountID, assetType),
			Name:        name,
			Provider:    provider,
			Type:        assetType,
			Region:      firstNonBlank(region, "unknown"),
			Environment: environment,
			IP:          firstNonBlank(ip, "-"),
			Owner:       owner,
			Status:      firstNonBlank(rawStatus, cloudUIStatus(dbStatus)),
		})
	}
	return items, rows.Err()
}

func (s *CloudResourceStore) CloudResourcesByAccount(ctx context.Context, account domain.CloudAccount) ([]domain.CloudResource, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("database is not configured")
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT provider, account_id, resource_type, resource_id, name, region, raw_status, raw_json
FROM cmdb.cloud_resource_snapshots
WHERE provider = $1
  AND account_id = $2
ORDER BY resource_type ASC, name ASC
`, account.Provider, account.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resources := make([]domain.CloudResource, 0)
	for rows.Next() {
		var resource domain.CloudResource
		var rawJSON []byte
		if err := rows.Scan(
			&resource.Provider,
			&resource.AccountID,
			&resource.ResourceType,
			&resource.ResourceID,
			&resource.Name,
			&resource.Region,
			&resource.RawStatus,
			&rawJSON,
		); err != nil {
			return nil, err
		}
		resource.Raw = map[string]any{}
		if len(rawJSON) > 0 {
			_ = json.Unmarshal(rawJSON, &resource.Raw)
		}
		resources = append(resources, resource)
	}
	return resources, rows.Err()
}

func cloudResourceFolderID(accountID string, assetType string) string {
	switch strings.ToUpper(strings.TrimSpace(assetType)) {
	case "DNS_DOMAIN", "DNS_RECORD":
		return accountID + "-dns"
	default:
		return accountID + "-compute"
	}
}

func cloudExternalID(account domain.CloudAccount, resource domain.CloudResource) string {
	return account.ID + ":" + resource.ResourceType + ":" + resource.ResourceID
}

func cloudDBStatus(rawStatus string) string {
	switch strings.ToLower(strings.TrimSpace(rawStatus)) {
	case "running", "available":
		return "active"
	case "stopped", "deleted":
		return "inactive"
	case "":
		return "unknown"
	default:
		return "maintenance"
	}
}

func cloudUIStatus(dbStatus string) string {
	if dbStatus == "active" {
		return "Running"
	}
	return dbStatus
}

func shortCloudHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])[:16]
}
