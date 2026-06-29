package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"aiops-cmdb/services/api-go/internal/domain"
)

type DiagnosisTaskStore struct {
	db *sql.DB
}

func NewDiagnosisTaskStore(db *sql.DB) *DiagnosisTaskStore {
	return &DiagnosisTaskStore{db: db}
}

func (s *DiagnosisTaskStore) EnsureSchema(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("database is not configured")
	}
	_, err := s.db.ExecContext(ctx, `
CREATE SCHEMA IF NOT EXISTS cmdb;

CREATE TABLE IF NOT EXISTS cmdb.diagnosis_tasks (
  id text PRIMARY KEY,
  source text NOT NULL,
  title text NOT NULL,
  severity text NOT NULL,
  status text NOT NULL,
  priority text NOT NULL,
  asset_id text NOT NULL DEFAULT '',
  asset_name text NOT NULL DEFAULT '',
  alert_content text NOT NULL DEFAULT '',
  raw_event text NOT NULL DEFAULT '',
  context_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
  report jsonb,
  error_message text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  started_at timestamptz,
  finished_at timestamptz,
  updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS source text NOT NULL DEFAULT 'manual';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS title text NOT NULL DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS severity text NOT NULL DEFAULT 'P2';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'pending';
ALTER TABLE cmdb.diagnosis_tasks ALTER COLUMN status TYPE text USING status::text;
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS priority text NOT NULL DEFAULT 'P2';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS asset_id text NOT NULL DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS asset_name text NOT NULL DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS alert_content text NOT NULL DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS raw_event text NOT NULL DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS context_hash text NOT NULL DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ALTER COLUMN context_hash SET DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS model text NOT NULL DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ALTER COLUMN model SET DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS context_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS report jsonb;
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS error_message text NOT NULL DEFAULT '';
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS started_at timestamptz;
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS finished_at timestamptz;
ALTER TABLE cmdb.diagnosis_tasks ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

CREATE INDEX IF NOT EXISTS idx_diagnosis_tasks_status_created
ON cmdb.diagnosis_tasks(status, created_at DESC);
`)
	return err
}

func (s *DiagnosisTaskStore) Create(ctx context.Context, req domain.DiagnosisTaskCreateRequest) (domain.DiagnosisTask, error) {
	if s == nil || s.db == nil {
		return domain.DiagnosisTask{}, errors.New("database is not configured")
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Source = strings.TrimSpace(req.Source)
	req.Severity = strings.TrimSpace(req.Severity)
	req.Priority = strings.TrimSpace(req.Priority)
	if req.Title == "" {
		return domain.DiagnosisTask{}, errors.New("title is required")
	}
	if req.Source == "" {
		req.Source = "manual"
	}
	if req.Severity == "" {
		req.Severity = "P2"
	}
	if req.Priority == "" {
		req.Priority = req.Severity
	}
	if req.Context == nil {
		req.Context = map[string]any{}
	}
	contextJSON, err := json.Marshal(req.Context)
	if err != nil {
		return domain.DiagnosisTask{}, err
	}
	id := randomUUID()
	row := s.db.QueryRowContext(ctx, `
INSERT INTO cmdb.diagnosis_tasks (
  id, source, title, severity, status, priority, asset_id, asset_name, alert_content, raw_event, context_hash, model, context_snapshot
)
VALUES ($1, $2, $3, $4, 'pending', $5, $6, $7, $8, $9, $10, 'pending', $11::jsonb)
RETURNING id, source, title, severity, status, priority, asset_id, asset_name, alert_content, raw_event,
  context_snapshot, report, error_message, created_at, started_at, finished_at
`, id, req.Source, req.Title, req.Severity, req.Priority, strings.TrimSpace(req.AssetID), strings.TrimSpace(req.AssetName), strings.TrimSpace(req.AlertContent), strings.TrimSpace(req.RawEvent), taskContextHash(req, contextJSON), string(contextJSON))
	return scanDiagnosisTask(row)
}

func (s *DiagnosisTaskStore) List(ctx context.Context) ([]domain.DiagnosisTask, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("database is not configured")
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, source, title, severity, status, priority, asset_id, asset_name, alert_content, raw_event,
  context_snapshot, report, error_message, created_at, started_at, finished_at
FROM cmdb.diagnosis_tasks
ORDER BY created_at DESC
LIMIT 80
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]domain.DiagnosisTask, 0)
	for rows.Next() {
		task, err := scanDiagnosisTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (s *DiagnosisTaskStore) Task(ctx context.Context, id string) (domain.DiagnosisTask, error) {
	if s == nil || s.db == nil {
		return domain.DiagnosisTask{}, errors.New("database is not configured")
	}
	row := s.db.QueryRowContext(ctx, `
SELECT id, source, title, severity, status, priority, asset_id, asset_name, alert_content, raw_event,
  context_snapshot, report, error_message, created_at, started_at, finished_at
FROM cmdb.diagnosis_tasks
WHERE id = $1
`, strings.TrimSpace(id))
	return scanDiagnosisTask(row)
}

func (s *DiagnosisTaskStore) Delete(ctx context.Context, id string) error {
	if s == nil || s.db == nil {
		return errors.New("database is not configured")
	}
	result, err := s.db.ExecContext(ctx, `
DELETE FROM cmdb.diagnosis_tasks
WHERE id = $1
`, strings.TrimSpace(id))
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *DiagnosisTaskStore) MarkQueued(ctx context.Context, id string) (domain.DiagnosisTask, error) {
	return s.updateStatus(ctx, id, "queued", "", nil)
}

func (s *DiagnosisTaskStore) MarkRunning(ctx context.Context, id string) (domain.DiagnosisTask, error) {
	if s == nil || s.db == nil {
		return domain.DiagnosisTask{}, errors.New("database is not configured")
	}
	row := s.db.QueryRowContext(ctx, `
UPDATE cmdb.diagnosis_tasks
SET status = 'running',
    error_message = '',
    started_at = COALESCE(started_at, now()),
    updated_at = now()
WHERE id = $1
RETURNING id, source, title, severity, status, priority, asset_id, asset_name, alert_content, raw_event,
  context_snapshot, report, error_message, created_at, started_at, finished_at
`, strings.TrimSpace(id))
	return scanDiagnosisTask(row)
}

func (s *DiagnosisTaskStore) Complete(ctx context.Context, id string, report domain.DiagnosisSummary) (domain.DiagnosisTask, error) {
	reportJSON, err := json.Marshal(report)
	if err != nil {
		return domain.DiagnosisTask{}, err
	}
	return s.updateStatus(ctx, id, "completed", "", reportJSON)
}

func (s *DiagnosisTaskStore) Fail(ctx context.Context, id string, message string) (domain.DiagnosisTask, error) {
	return s.updateStatus(ctx, id, "failed", strings.TrimSpace(message), nil)
}

func (s *DiagnosisTaskStore) updateStatus(ctx context.Context, id string, status string, message string, reportJSON []byte) (domain.DiagnosisTask, error) {
	if s == nil || s.db == nil {
		return domain.DiagnosisTask{}, errors.New("database is not configured")
	}
	row := s.db.QueryRowContext(ctx, `
UPDATE cmdb.diagnosis_tasks
SET status = $2::text,
    error_message = $3,
    report = COALESCE($4::jsonb, report),
    finished_at = CASE WHEN $2::text IN ('completed', 'failed') THEN now() ELSE finished_at END,
    updated_at = now()
WHERE id = $1
RETURNING id, source, title, severity, status, priority, asset_id, asset_name, alert_content, raw_event,
  context_snapshot, report, error_message, created_at, started_at, finished_at
`, strings.TrimSpace(id), status, message, nullableJSON(reportJSON))
	return scanDiagnosisTask(row)
}

type diagnosisTaskScanner interface {
	Scan(dest ...any) error
}

func scanDiagnosisTask(scanner diagnosisTaskScanner) (domain.DiagnosisTask, error) {
	var task domain.DiagnosisTask
	var contextJSON []byte
	var reportJSON []byte
	var errorMessage sql.NullString
	var createdAt time.Time
	var startedAt sql.NullTime
	var finishedAt sql.NullTime
	err := scanner.Scan(
		&task.ID,
		&task.Source,
		&task.Title,
		&task.Severity,
		&task.Status,
		&task.Priority,
		&task.AssetID,
		&task.AssetName,
		&task.AlertContent,
		&task.RawEvent,
		&contextJSON,
		&reportJSON,
		&errorMessage,
		&createdAt,
		&startedAt,
		&finishedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.DiagnosisTask{}, ErrNotFound
		}
		return domain.DiagnosisTask{}, err
	}
	task.ContextSnapshot = map[string]any{}
	if len(contextJSON) > 0 {
		_ = json.Unmarshal(contextJSON, &task.ContextSnapshot)
	}
	if len(reportJSON) > 0 {
		_ = json.Unmarshal(reportJSON, &task.Report)
	}
	if errorMessage.Valid {
		task.ErrorMessage = errorMessage.String
	}
	task.CreatedAt = formatTime(createdAt)
	task.StartedAt = formatNullTime(startedAt)
	task.FinishedAt = formatNullTime(finishedAt)
	return task, nil
}

func nullableJSON(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return string(value)
}

func formatNullTime(value sql.NullTime) string {
	if !value.Valid {
		return ""
	}
	return formatTime(value.Time)
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Local().Format("2006-01-02 15:04:05")
}

func randomHex(size int) string {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return time.Now().Format("20060102150405")
	}
	return hex.EncodeToString(buf)
}

func randomUUID() string {
	value := randomHex(16)
	if len(value) < 32 {
		return "00000000-0000-4000-8000-000000000000"
	}
	return value[0:8] + "-" + value[8:12] + "-4" + value[13:16] + "-8" + value[17:20] + "-" + value[20:32]
}

func taskContextHash(req domain.DiagnosisTaskCreateRequest, contextJSON []byte) string {
	sum := sha256.Sum256([]byte(req.Title + "|" + req.Source + "|" + req.AssetID + "|" + req.RawEvent + "|" + string(contextJSON)))
	return hex.EncodeToString(sum[:])
}
