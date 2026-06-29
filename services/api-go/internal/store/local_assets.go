package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"strings"

	"aiops-cmdb/services/api-go/internal/domain"
)

type LocalAssetStore struct {
	db *sql.DB
}

type LocalAssetSaveResult struct {
	Item    domain.AssetInventoryItem
	Created bool
}

func NewLocalAssetStore(db *sql.DB) *LocalAssetStore {
	return &LocalAssetStore{db: db}
}

func (s *LocalAssetStore) EnsureSchema(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("database is not configured")
	}
	_, err := s.db.ExecContext(ctx, `
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE SCHEMA IF NOT EXISTS cmdb;

DO $$
BEGIN
  CREATE TYPE cmdb.asset_status AS ENUM ('active', 'inactive', 'maintenance', 'retired', 'unknown');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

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

UPDATE cmdb.assets
SET deleted_at = now(),
    updated_at = now()
WHERE source = 'local'
  AND deleted_at IS NULL
  AND (external_id LIKE 'ip:%' OR external_id LIKE 'name:%');
`)
	return err
}

func (s *LocalAssetStore) LocalAssets(ctx context.Context) ([]domain.AssetInventoryItem, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("database is not configured")
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT external_id, type, name, environment, COALESCE(owner, ''), status::text,
       COALESCE(metadata->>'ip', ''),
       COALESCE(metadata->>'region', ''),
       COALESCE(metadata->>'uiStatus', '')
FROM cmdb.assets
WHERE source = 'local'
  AND deleted_at IS NULL
ORDER BY updated_at DESC, name ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.AssetInventoryItem, 0)
	for rows.Next() {
		var externalID, assetType, name, environment, owner, dbStatus, ip, region, uiStatus string
		if err := rows.Scan(&externalID, &assetType, &name, &environment, &owner, &dbStatus, &ip, &region, &uiStatus); err != nil {
			return nil, err
		}
		if uiStatus == "" {
			uiStatus = localUIStatus(dbStatus)
		}
		items = append(items, domain.AssetInventoryItem{
			ID:          "local-" + shortHash(externalID),
			FolderID:    "local",
			Name:        name,
			Provider:    "local",
			Type:        assetType,
			Region:      firstNonBlank(region, "local"),
			Environment: environment,
			IP:          firstNonBlank(ip, "-"),
			Owner:       owner,
			Status:      uiStatus,
		})
	}
	return items, rows.Err()
}

func (s *LocalAssetStore) DeleteLocalAsset(ctx context.Context, id string) error {
	if s == nil || s.db == nil {
		return errors.New("database is not configured")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("asset id is required")
	}
	result, err := s.db.ExecContext(ctx, `
UPDATE cmdb.assets
SET deleted_at = now(),
    updated_at = now()
WHERE source = 'local'
  AND deleted_at IS NULL
  AND ('local-' || substring(encode(sha256(external_id::bytea), 'hex') from 1 for 16)) = $1
`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *LocalAssetStore) SaveLocalAssets(ctx context.Context, requests []domain.LocalAssetRequest, origin string) ([]LocalAssetSaveResult, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("database is not configured")
	}
	results := make([]LocalAssetSaveResult, 0, len(requests))
	for _, req := range requests {
		normalized, err := normalizeLocalAsset(req)
		if err != nil {
			return nil, err
		}
		metadata := map[string]any{
			"provider": "local",
			"ip":       normalized.IP,
			"region":   normalized.Region,
			"uiStatus": normalized.Status,
			"origin":   firstNonBlank(origin, "manual"),
		}
		metadataBytes, err := json.Marshal(metadata)
		if err != nil {
			return nil, err
		}
		dbStatus := localDBStatus(normalized.Status)
		externalID := localExternalID(normalized)
		var created bool
		err = s.db.QueryRowContext(ctx, `
INSERT INTO cmdb.assets (
  source, external_id, type, name, environment, owner, status, metadata
)
VALUES ('local', $1, $2, $3, $4, $5, $6::cmdb.asset_status, $7::jsonb)
ON CONFLICT (source, external_id) WHERE deleted_at IS NULL
DO UPDATE SET
  type = EXCLUDED.type,
  name = EXCLUDED.name,
  environment = EXCLUDED.environment,
  owner = EXCLUDED.owner,
  status = EXCLUDED.status,
  metadata = cmdb.assets.metadata || EXCLUDED.metadata,
  version = cmdb.assets.version + 1,
  updated_at = now()
RETURNING (xmax = 0)
`, externalID, normalized.Type, normalized.Name, normalized.Environment, nullableString(normalized.Owner), dbStatus, string(metadataBytes)).Scan(&created)
		if err != nil {
			return nil, err
		}
		results = append(results, LocalAssetSaveResult{
			Created: created,
			Item: domain.AssetInventoryItem{
				ID:          "local-" + shortHash(externalID),
				FolderID:    "local",
				Name:        normalized.Name,
				Provider:    "local",
				Type:        normalized.Type,
				Region:      normalized.Region,
				Environment: normalized.Environment,
				IP:          firstNonBlank(normalized.IP, "-"),
				Owner:       normalized.Owner,
				Status:      normalized.Status,
			},
		})
	}
	return results, nil
}

func normalizeLocalAsset(req domain.LocalAssetRequest) (domain.LocalAssetRequest, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Type = strings.TrimSpace(req.Type)
	req.IP = strings.TrimSpace(req.IP)
	req.Region = strings.TrimSpace(req.Region)
	req.Environment = strings.TrimSpace(req.Environment)
	req.Owner = strings.TrimSpace(req.Owner)
	req.Status = strings.TrimSpace(req.Status)
	if req.Name == "" {
		return domain.LocalAssetRequest{}, errors.New("name is required")
	}
	if req.Type == "" {
		req.Type = "Host"
	}
	if req.Environment == "" {
		req.Environment = "unknown"
	}
	if req.Region == "" {
		req.Region = "local"
	}
	if req.Status == "" {
		req.Status = "healthy"
	}
	if req.Status != "healthy" && req.Status != "warning" {
		req.Status = "warning"
	}
	if req.IP == "localhost" {
		req.IP = "127.0.0.1"
	}
	if req.IP != "" && net.ParseIP(req.IP) == nil {
		return domain.LocalAssetRequest{}, errors.New("ip is invalid")
	}
	return req, nil
}

func localExternalID(req domain.LocalAssetRequest) string {
	assetType := strings.ToLower(req.Type)
	if req.IP != "" {
		return assetType + ":ip:" + req.IP
	}
	return assetType + ":name:" + strings.ToLower(req.Name)
}

func localDBStatus(status string) string {
	if status == "healthy" {
		return "active"
	}
	return "maintenance"
}

func localUIStatus(status string) string {
	if status == "active" {
		return "healthy"
	}
	return "warning"
}

func nullableString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func shortHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])[:16]
}
