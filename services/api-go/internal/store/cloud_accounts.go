package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"aiops-cmdb/services/api-go/internal/domain"
)

type CloudAccountStore struct {
	db *sql.DB
}

func NewCloudAccountStore(db *sql.DB) *CloudAccountStore {
	return &CloudAccountStore{db: db}
}

func (s *CloudAccountStore) EnsureSchema(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("database is not configured")
	}
	_, err := s.db.ExecContext(ctx, `
CREATE SCHEMA IF NOT EXISTS cmdb;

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
`)
	return err
}

func (s *CloudAccountStore) SaveAliyunAccount(ctx context.Context, req domain.CloudAccountRequest) (domain.CloudAccount, error) {
	if s == nil || s.db == nil {
		return domain.CloudAccount{}, errors.New("database is not configured")
	}
	name := strings.TrimSpace(req.Name)
	accessKeyID := strings.TrimSpace(req.AccessKeyID)
	accessKeySecret := strings.TrimSpace(req.AccessKeySecret)
	region := strings.TrimSpace(req.DefaultRegion)
	if name == "" {
		name = "阿里云账号"
	}
	if region == "" {
		region = "all-regions"
	}
	if accessKeyID == "" || accessKeySecret == "" {
		return domain.CloudAccount{}, errors.New("accessKeyId and accessKeySecret are required")
	}
	id := aliyunAccountID(accessKeyID)
	folderID := id

	var account domain.CloudAccount
	var lastSyncAt sql.NullTime
	var lastSyncSummary sql.NullString
	err := s.db.QueryRowContext(ctx, `
INSERT INTO cmdb.cloud_accounts (
  id, provider, name, folder_id, access_key_id, access_key_secret, default_region, status
)
VALUES ($1, 'aliyun', $2, $3, $4, $5, $6, 'saved')
ON CONFLICT (provider, access_key_id) WHERE deleted_at IS NULL
DO UPDATE SET
  name = EXCLUDED.name,
  folder_id = EXCLUDED.folder_id,
  access_key_secret = EXCLUDED.access_key_secret,
  default_region = EXCLUDED.default_region,
  status = 'saved',
  deleted_at = NULL,
  updated_at = now()
RETURNING id, folder_id, provider, name, access_key_id, access_key_secret, default_region, status, last_sync_at, last_sync_summary
`, id, name, folderID, accessKeyID, accessKeySecret, region).Scan(
		&account.ID,
		&account.FolderID,
		&account.Provider,
		&account.Name,
		&account.AccessKeyID,
		&accessKeySecret,
		&account.DefaultRegion,
		&account.Status,
		&lastSyncAt,
		&lastSyncSummary,
	)
	if err != nil {
		return domain.CloudAccount{}, err
	}
	account.SecretMasked = maskSecret(accessKeySecret)
	account.LastSyncAt = formatSyncTime(lastSyncAt)
	if lastSyncSummary.Valid {
		account.LastSyncSummary = lastSyncSummary.String
	}
	return account, nil
}

func (s *CloudAccountStore) AliyunAccounts(ctx context.Context) ([]domain.CloudAccount, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("database is not configured")
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, folder_id, provider, name, access_key_id, access_key_secret, default_region, status, last_sync_at, last_sync_summary
FROM cmdb.cloud_accounts
WHERE provider = 'aliyun'
  AND deleted_at IS NULL
ORDER BY updated_at DESC, name ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	accounts := make([]domain.CloudAccount, 0)
	for rows.Next() {
		account, _, err := scanCloudAccount(rows)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}

func (s *CloudAccountStore) AliyunAccount(ctx context.Context, id string) (domain.CloudAccount, string, error) {
	if s == nil || s.db == nil {
		return domain.CloudAccount{}, "", errors.New("database is not configured")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.CloudAccount{}, "", ErrNotFound
	}
	row := s.db.QueryRowContext(ctx, `
SELECT id, folder_id, provider, name, access_key_id, access_key_secret, default_region, status, last_sync_at, last_sync_summary
FROM cmdb.cloud_accounts
WHERE id = $1
  AND provider = 'aliyun'
  AND deleted_at IS NULL
`, id)
	return scanCloudAccount(row)
}

func (s *CloudAccountStore) RenameAliyunAccount(ctx context.Context, id string, name string) (domain.CloudAccount, error) {
	if s == nil || s.db == nil {
		return domain.CloudAccount{}, errors.New("database is not configured")
	}
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)
	if id == "" {
		return domain.CloudAccount{}, ErrNotFound
	}
	if name == "" {
		return domain.CloudAccount{}, errors.New("name is required")
	}
	var account domain.CloudAccount
	var secret string
	var lastSyncAt sql.NullTime
	var lastSyncSummary sql.NullString
	err := s.db.QueryRowContext(ctx, `
UPDATE cmdb.cloud_accounts
SET name = $2,
    updated_at = now()
WHERE id = $1
  AND provider = 'aliyun'
  AND deleted_at IS NULL
RETURNING id, folder_id, provider, name, access_key_id, access_key_secret, default_region, status, last_sync_at, last_sync_summary
`, id, name).Scan(
		&account.ID,
		&account.FolderID,
		&account.Provider,
		&account.Name,
		&account.AccessKeyID,
		&secret,
		&account.DefaultRegion,
		&account.Status,
		&lastSyncAt,
		&lastSyncSummary,
	)
	if err != nil {
		return domain.CloudAccount{}, err
	}
	account.SecretMasked = maskSecret(secret)
	account.LastSyncAt = formatSyncTime(lastSyncAt)
	if lastSyncSummary.Valid {
		account.LastSyncSummary = lastSyncSummary.String
	}
	return account, nil
}

func (s *CloudAccountStore) UpdateAliyunAccountStatus(ctx context.Context, id string, status string) (domain.CloudAccount, error) {
	if s == nil || s.db == nil {
		return domain.CloudAccount{}, errors.New("database is not configured")
	}
	var account domain.CloudAccount
	var secret string
	var lastSyncAt sql.NullTime
	var lastSyncSummary sql.NullString
	err := s.db.QueryRowContext(ctx, `
UPDATE cmdb.cloud_accounts
SET status = $2,
    updated_at = now()
WHERE id = $1
  AND provider = 'aliyun'
  AND deleted_at IS NULL
RETURNING id, folder_id, provider, name, access_key_id, access_key_secret, default_region, status, last_sync_at, last_sync_summary
`, id, status).Scan(
		&account.ID,
		&account.FolderID,
		&account.Provider,
		&account.Name,
		&account.AccessKeyID,
		&secret,
		&account.DefaultRegion,
		&account.Status,
		&lastSyncAt,
		&lastSyncSummary,
	)
	if err != nil {
		return domain.CloudAccount{}, err
	}
	account.SecretMasked = maskSecret(secret)
	account.LastSyncAt = formatSyncTime(lastSyncAt)
	if lastSyncSummary.Valid {
		account.LastSyncSummary = lastSyncSummary.String
	}
	return account, nil
}

func (s *CloudAccountStore) UpdateAliyunSyncResult(ctx context.Context, id string, summary string) (domain.CloudAccount, error) {
	if s == nil || s.db == nil {
		return domain.CloudAccount{}, errors.New("database is not configured")
	}
	var account domain.CloudAccount
	var secret string
	var lastSyncAt sql.NullTime
	var lastSyncSummary sql.NullString
	err := s.db.QueryRowContext(ctx, `
UPDATE cmdb.cloud_accounts
SET status = 'synced',
    last_sync_at = now(),
    last_sync_summary = $2,
    updated_at = now()
WHERE id = $1
  AND provider = 'aliyun'
  AND deleted_at IS NULL
RETURNING id, folder_id, provider, name, access_key_id, access_key_secret, default_region, status, last_sync_at, last_sync_summary
`, id, summary).Scan(
		&account.ID,
		&account.FolderID,
		&account.Provider,
		&account.Name,
		&account.AccessKeyID,
		&secret,
		&account.DefaultRegion,
		&account.Status,
		&lastSyncAt,
		&lastSyncSummary,
	)
	if err != nil {
		return domain.CloudAccount{}, err
	}
	account.SecretMasked = maskSecret(secret)
	account.LastSyncAt = formatSyncTime(lastSyncAt)
	if lastSyncSummary.Valid {
		account.LastSyncSummary = lastSyncSummary.String
	}
	return account, nil
}

type cloudAccountScanner interface {
	Scan(dest ...any) error
}

func scanCloudAccount(scanner cloudAccountScanner) (domain.CloudAccount, string, error) {
	var account domain.CloudAccount
	var secret string
	var lastSyncAt sql.NullTime
	var lastSyncSummary sql.NullString
	err := scanner.Scan(
		&account.ID,
		&account.FolderID,
		&account.Provider,
		&account.Name,
		&account.AccessKeyID,
		&secret,
		&account.DefaultRegion,
		&account.Status,
		&lastSyncAt,
		&lastSyncSummary,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.CloudAccount{}, "", ErrNotFound
		}
		return domain.CloudAccount{}, "", err
	}
	account.SecretMasked = maskSecret(secret)
	account.LastSyncAt = formatSyncTime(lastSyncAt)
	if lastSyncSummary.Valid {
		account.LastSyncSummary = lastSyncSummary.String
	}
	return account, secret, nil
}

func aliyunAccountID(accessKeyID string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(accessKeyID)))
	return "aliyun-" + hex.EncodeToString(sum[:])[:16]
}

func formatSyncTime(value sql.NullTime) string {
	if !value.Valid {
		return ""
	}
	if time.Since(value.Time) < time.Minute {
		return "刚刚"
	}
	return value.Time.Format("2006-01-02 15:04")
}
