# 云资产接入归档

## 当前范围

- 云目录当前只保留阿里云和本地两个入口。
- 当前已实现阿里云账号保存、AK/SK 测试、ECS 同步、RDS 同步、资产页展示。
- 阿里云支持多个账号：`阿里云` 是厂商目录，每个云账号会作为它下面的一个子目录。
- 每个阿里云账号下再分资源类型子目录：`ECS/RDS` 和 `DNS`。
- 腾讯云入口暂时删除，等有真实导入或同步能力后再加。
- 本地目录保留入口，但默认不展示示例资产；没有导入就保持空目录。

## 阿里云接入规则

- `AccessKey.csv` 只由后端读取，前端不保存明文 Secret。
- 保存账号后写入 PostgreSQL 的 `cmdb.cloud_accounts`，接口只返回脱敏后的 Secret。
- 账号 ID 由 AccessKey ID 生成；重复导入同一个 AccessKey 会幂等更新同一条账号记录。
- 首次导入后，后续启动和页面加载从数据库读取账号，不需要重复导入 `AccessKey.csv`。
- AK/SK 测试调用 `DescribeRegions`，只验证凭证是否可用。
- 测试通过不代表一定有资产；资产是否展示取决于同步结果。
- 资产同步默认使用 `all-regions`，后端先获取全部 Region，再逐个同步 ECS 和 RDS。
- DNS 同步调用阿里云云解析 DNS OpenAPI：`DescribeDomains` 获取域名，`DescribeDomainRecords` 获取解析记录。
- 同步结果只覆盖当前账号子目录下的资产清单，并记录最近同步摘要；不会影响其他阿里云账号。

## 数据库表

- `cmdb.cloud_accounts` 保存云账号连接信息。
- 唯一键：`provider + access_key_id`，只约束未删除记录。
- Go API 启动时会幂等确保这张表存在；完整初始化 SQL 也保留在 `db/init/001_init.sql`。
- 当前本地版本直接保存 AccessKey Secret，后续生产化需要接入 KMS、Vault 或字段级加密。

## 云资源同步存储

- 云资源同步按三层保存：
  - `cmdb.cloud_resource_snapshots`：保存云厂商原始资源状态和 `raw_json`。
  - `cmdb.assets`：保存 CMDB 标准资产字段，用于资产页展示和后续关系图。
  - `cmdb.cloud_sync_jobs`：保存每次云同步任务的结果统计。
- 阿里云 ECS/RDS 的 `Running`、`Stopped`、`Available` 等原始状态写入 `cloud_resource_snapshots.raw_status`，同时保存在 `cmdb.assets.metadata.rawStatus`。
- `cmdb.assets.status` 仍使用 CMDB 标准枚举：`Running/Available` 映射为 `active`，其他云状态映射为 `maintenance/inactive/unknown`。
- 资产页展示云资产时优先显示 `metadata.rawStatus`，所以阿里云返回 `Running` 页面就显示 `Running`，不再提前翻译成“健康”。
- 云资产幂等键：`source=aliyun` + `external_id=accountId:resourceType:resourceId`。
- 页面目录挂载规则：
  - `ECS`、`RDS` 挂到 `阿里云 -> 账号 -> ECS/RDS`。
  - `DNS_DOMAIN`、`DNS_RECORD` 挂到 `阿里云 -> 账号 -> DNS`。

## Region 策略

- 前端不再要求填写默认 Region。
- 页面展示为“同步范围：全部 Region”。
- 后端保存空 Region 时默认写入 `all-regions`。
- 后续如果需要支持单 Region 同步，可以把 `defaultRegion` 作为过滤条件扩展，但默认仍应保持全 Region，避免漏掉资产。

## 后续扩展

- ECS/RDS 分页同步。
- SLB、VPC、安全组、Redis 等更多资源类型。
- 账号级同步任务记录和失败 Region 明细。
- 同步任务异步化，接入消息队列后由 worker 执行。

## 本地资产导入

- 本地资产必须写入 PostgreSQL 的 `cmdb.assets`，不再使用前端或内存示例数据。
- 本地目录默认可以为空；没有导入或发现就不展示资产。
- 当前支持三种入口：
  - CSV 导入：读取项目根目录 `local-assets.csv`。
  - 手动新增：页面表单提交单条本地资产。
  - 自动发现：从当前 `config/api.yaml` 发现 PostgreSQL、Redis、vLLM、Go API、Python AI 等已配置组件。
- 三种入口统一使用 `source='local'`，并用 IP 优先、名称兜底生成 `external_id`，通过 `cmdb.assets(source, external_id)` 幂等 upsert。
- 页面读取 `/api/assets` 时，会从 PostgreSQL 读取本地资产并挂到 `本地` 目录。
- 本地资产支持手动删除：页面删除按钮调用 `DELETE /api/local/assets/{assetId}`，后端软删除 `cmdb.assets.deleted_at`。

### CSV 字段

```csv
name,type,ip,environment,owner,status,region
node-prod-12,Bare Metal,192.0.2.12,prod,基础设施,healthy,local-idc-a
```

- `name` 必填。
- `status` 支持 `healthy` 和 `warning`；数据库状态会映射到 `active` 或 `maintenance`，原始 UI 状态保存在 `metadata.uiStatus`。
