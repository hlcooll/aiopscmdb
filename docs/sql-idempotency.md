# SQL 幂等规范

## 基本原则

后续所有 PostgreSQL SQL 都必须能重复执行。

要求：
- 扩展使用 `CREATE EXTENSION IF NOT EXISTS`。
- Schema 使用 `CREATE SCHEMA IF NOT EXISTS`。
- 表使用 `CREATE TABLE IF NOT EXISTS`。
- 索引使用 `CREATE INDEX IF NOT EXISTS`。
- 枚举类型使用 `DO $$ ... EXCEPTION WHEN duplicate_object THEN NULL; END $$;`。
- 函数使用 `CREATE OR REPLACE FUNCTION`。
- 触发器先 `DROP TRIGGER IF EXISTS`，再 `CREATE TRIGGER`。
- 初始化数据使用 `INSERT ... ON CONFLICT ... DO UPDATE/NOTHING`。

## 数据幂等策略

资产：
- 用 `source + external_id` 作为业务唯一键。
- 同步、导入、重复上报都走 UPSERT。

关系：
- 用 `source_asset_id + target_asset_id + relation_type` 作为业务唯一键。
- 重复同步关系只更新 metadata 和 updated_at。

告警：
- 用 `fingerprint` 作为活跃告警唯一键。
- 重复告警更新 `repeat_count`、`last_seen_at` 和 `raw_payload`。

AI 诊断：
- 用 `alert_id + context_hash + model + prompt_version` 做诊断任务唯一键。
- 同一告警、同一上下文、同一模型不要重复创建任务。

接口幂等：
- 写接口支持 `Idempotency-Key`。
- 同一个 key 和同一个 request hash 返回同一结果。
- 同一个 key 但 request hash 不同返回冲突。

## 推荐 UPSERT 示例

资产写入：

```sql
INSERT INTO cmdb.assets (
  source,
  external_id,
  type,
  name,
  environment,
  owner,
  status,
  metadata
)
VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8
)
ON CONFLICT (source, external_id)
WHERE deleted_at IS NULL
DO UPDATE SET
  type = EXCLUDED.type,
  name = EXCLUDED.name,
  environment = EXCLUDED.environment,
  owner = EXCLUDED.owner,
  status = EXCLUDED.status,
  metadata = EXCLUDED.metadata,
  version = cmdb.assets.version + 1,
  updated_at = now();
```

告警写入：

```sql
INSERT INTO cmdb.alerts (
  source,
  fingerprint,
  level,
  title,
  asset_id,
  app_name,
  labels,
  raw_payload,
  first_seen_at,
  last_seen_at
)
VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, now(), now()
)
ON CONFLICT (fingerprint)
WHERE status IN ('firing', 'acknowledged', 'silenced')
DO UPDATE SET
  repeat_count = cmdb.alerts.repeat_count + 1,
  level = EXCLUDED.level,
  title = EXCLUDED.title,
  asset_id = EXCLUDED.asset_id,
  app_name = EXCLUDED.app_name,
  labels = EXCLUDED.labels,
  raw_payload = EXCLUDED.raw_payload,
  last_seen_at = now(),
  updated_at = now();
```

## 注意事项

- 不要只在应用层判断重复，必须让数据库唯一约束兜底。
- 所有外部同步数据都必须有稳定 `source` 和 `external_id`。
- 告警必须有稳定 `fingerprint`。
- AI 诊断必须有 `context_hash`，否则重复点击会产生重复任务。
- 状态流转要带状态条件，例如 `WHERE status = 'pending'`，避免多 worker 重复处理。
