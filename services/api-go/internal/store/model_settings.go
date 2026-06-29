package store

import (
	"context"
	"database/sql"
	"errors"

	"aiops-cmdb/services/api-go/internal/domain"
)

type ModelSettingsStore struct {
	db *sql.DB
}

func NewModelSettingsStore(db *sql.DB) *ModelSettingsStore {
	return &ModelSettingsStore{db: db}
}

func (s *ModelSettingsStore) Default(ctx context.Context) (domain.ModelStatus, error) {
	if s == nil || s.db == nil {
		return domain.ModelStatus{}, errors.New("database is not configured")
	}

	var model domain.ModelStatus
	err := s.db.QueryRowContext(ctx, `
SELECT provider, name, base_url, model, COALESCE(api_key_ref, ''), timeout_seconds, stream_enabled
FROM cmdb.model_settings
WHERE is_default IS TRUE
ORDER BY updated_at DESC
LIMIT 1
`).Scan(
		&model.Provider,
		&model.Name,
		&model.BaseURL,
		&model.Model,
		&model.APIKey,
		&model.TimeoutSeconds,
		&model.StreamEnabled,
	)
	if err != nil {
		return domain.ModelStatus{}, err
	}
	model.Online = true
	model.StatusText = "SQL 配置已加载"
	return model, nil
}

func (s *ModelSettingsStore) SaveDefault(ctx context.Context, req domain.ModelSettingsUpdateRequest) (domain.ModelStatus, error) {
	if s == nil || s.db == nil {
		return domain.ModelStatus{}, errors.New("database is not configured")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.ModelStatus{}, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE cmdb.model_settings SET is_default = false WHERE is_default IS TRUE`); err != nil {
		return domain.ModelStatus{}, err
	}

	var model domain.ModelStatus
	err = tx.QueryRowContext(ctx, `
INSERT INTO cmdb.model_settings (
  provider, name, base_url, model, api_key_ref, timeout_seconds, stream_enabled, is_default
)
VALUES ($1, $2, $3, $4, $5, $6, $7, true)
ON CONFLICT (provider, name)
DO UPDATE SET
  base_url = EXCLUDED.base_url,
  model = EXCLUDED.model,
  api_key_ref = EXCLUDED.api_key_ref,
  timeout_seconds = EXCLUDED.timeout_seconds,
  stream_enabled = EXCLUDED.stream_enabled,
  is_default = true,
  updated_at = now()
RETURNING provider, name, base_url, model, COALESCE(api_key_ref, ''), timeout_seconds, stream_enabled
`,
		req.Provider,
		req.Name,
		req.BaseURL,
		req.Model,
		req.APIKey,
		req.TimeoutSeconds,
		req.StreamEnabled,
	).Scan(
		&model.Provider,
		&model.Name,
		&model.BaseURL,
		&model.Model,
		&model.APIKey,
		&model.TimeoutSeconds,
		&model.StreamEnabled,
	)
	if err != nil {
		return domain.ModelStatus{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.ModelStatus{}, err
	}

	model.Online = true
	model.StatusText = "SQL 配置已保存"
	return model, nil
}
