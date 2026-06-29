# 后端 API

当前前端保持精简，只启用两个页面：

- 总览
- 模型设置

Go API 默认监听：

```text
http://localhost:8080
```

配置文件：

```text
services/api-go/config.yml
```

## 健康检查

```http
GET /healthz
```

响应：

```json
{
  "status": "ok",
  "service": "api-go"
}
```

## 总览聚合

```http
GET /api/dashboard
```

用途：

- 给总览页一次性返回 KPI、资产图谱、活跃告警、AI 诊断摘要、模型状态和运维信号。
- 前端总览页只依赖这个聚合接口。

响应结构：

```json
{
  "overview": {},
  "graph": {},
  "alerts": [],
  "diagnosis": {},
  "signals": []
}
```

## 资产清单

```http
GET /api/assets
```

用途：

- 返回资产页需要的资产分组和清单。
- 当前按阿里云、腾讯云、本地三类组织。

响应结构：

```json
{
  "total": 9,
  "folders": [
    {
      "id": "cloud",
      "parentId": "root",
      "name": "云",
      "folderType": "cloud"
    }
  ],
  "groups": [
    {
      "provider": "aliyun",
      "displayName": "阿里云",
      "total": 3,
      "healthy": 2,
      "warning": 1,
      "items": []
    }
  ]
}
```

### 添加资产子目录

```http
POST /api/assets/folders
Content-Type: application/json
```

请求：

```json
{
  "parentId": "aliyun",
  "name": "生产账号",
  "folderType": "custom"
}
```

当前行为：
- 在内存资产目录树中创建子目录。
- 返回更新后的资产目录和资产清单。
- 后续应改为落 PostgreSQL。

### 阿里云账号接入

```http
POST /api/cloud/aliyun/accounts/from-csv
```

从项目根目录的 `AccessKey.csv` 读取 `AccessKey ID` 和 `AccessKey Secret`，保存到 PostgreSQL `cmdb.cloud_accounts`。响应会脱敏 Secret。

```http
GET /api/cloud/aliyun/accounts
```

返回已保存的阿里云账号列表。资产目录会把这些账号展示为 `阿里云` 下的子目录。

```http
POST /api/cloud/aliyun/accounts
Content-Type: application/json
```

手动保存阿里云账号：

```json
{
  "name": "阿里云生产账号",
  "accessKeyId": "ALIYUN_ACCESS_KEY_ID",
  "accessKeySecret": "******",
  "defaultRegion": "all-regions"
}
```

```http
POST /api/cloud/aliyun/accounts/test
```

兼容接口：取第一个阿里云账号，调用阿里云 OpenAPI `DescribeRegions` 测试 AK/SK 是否可用。

```http
POST /api/cloud/aliyun/accounts/{accountId}/test
```

按账号 ID 测试指定阿里云账号。

```http
POST /api/cloud/aliyun/accounts/sync
```

兼容接口：取第一个阿里云账号，默认先调用阿里云 OpenAPI `DescribeRegions` 获取全部 Region，再逐个同步 ECS 和 RDS，并刷新资产页中的阿里云资产。

```http
POST /api/cloud/aliyun/accounts/{accountId}/sync
```

按账号 ID 同步指定阿里云账号；同步结果只刷新该账号子目录下的资产。

说明：AK/SK 测试通过只代表凭证可用，不代表当前账号下已有 ECS/RDS。资产页是否展示云资产以同步结果为准。

同步范围：

- ECS/RDS：全 Region 同步。
- DNS：同步云解析 DNS 域名和解析记录。
- 目录结构：`阿里云 -> 账号 -> ECS/RDS`、`阿里云 -> 账号 -> DNS`。

同步写入：

- `cmdb.cloud_resource_snapshots`：保存云厂商原始状态和 `raw_json`。
- `cmdb.assets`：保存标准 CMDB 资产，`metadata.rawStatus` 保留 `Running` 等原始状态。
- `cmdb.cloud_sync_jobs`：保存本次同步任务统计。

页面展示云资产状态时优先显示 `metadata.rawStatus`。

## 本地资产

```http
POST /api/local/assets/from-csv
```

读取项目根目录 `local-assets.csv`，写入 PostgreSQL `cmdb.assets`，并刷新资产页中的本地资产。

CSV 字段：

```csv
name,type,ip,environment,owner,status,region
node-prod-12,Bare Metal,192.0.2.12,prod,基础设施,healthy,local-idc-a
```

```http
POST /api/local/assets
Content-Type: application/json
```

手动新增或更新单条本地资产：

```json
{
  "name": "node-prod-12",
  "type": "Bare Metal",
  "ip": "192.0.2.12",
  "region": "local-idc-a",
  "environment": "prod",
  "owner": "基础设施",
  "status": "healthy"
}
```

```http
POST /api/local/assets/discover
```

从当前后端配置自动发现 PostgreSQL、Redis、vLLM、Go API、Python AI，并写入 `cmdb.assets`。

```http
DELETE /api/local/assets/{assetId}
```

软删除一条本地资产，实际更新 `cmdb.assets.deleted_at`，不会物理删除历史记录。删除后返回刷新后的资产清单。

三种入口统一使用 `source='local'`，通过 `type + ip/name` 生成 `external_id`，重复导入会更新同一资产。

## 模型配置

```http
GET /api/model-settings/default
```

从 PostgreSQL 的 `cmdb.model_settings` 读取默认模型配置；如果数据库不可用，则返回 Go 启动时的内存配置。

```http
PUT /api/model-settings/default
Content-Type: application/json
```

请求：

```json
{
  "provider": "vllm",
  "name": "QwQ-32B",
  "model": "QwQ-32B",
  "baseUrl": "http://localhost:8000/v1",
  "apiKey": "******",
  "timeoutSeconds": 120,
  "streamEnabled": true
}
```

行为：

- 幂等写入 `cmdb.model_settings`。
- 写入成功后同步更新 Go 内存态，供总览页展示。

## 连接测试

```http
POST /api/model-settings/test
```

Go API 调用 Python AI 服务 `/healthz`，返回 `online/offline`。

```http
POST /api/middleware/test
```

根据 `services/api-go/config.yml` 测试 PostgreSQL 和 Redis 连接。

## 总览诊断

```http
POST /api/alerts/:id/diagnose
```

总览页“开始诊断”使用该接口。Go 会按告警 ID 找到内存种子告警，调用 Python AI 服务；如果 Python AI 服务不可用，则返回 Go 内置 fallback 诊断摘要。

## 模型对话

```http
POST /api/ai/chat
Content-Type: application/json
```

总览页“和模型对话”窗口使用该接口。

请求：

```json
{
  "messages": [
    {
      "role": "user",
      "content": "当前告警下一步怎么排查？"
    }
  ],
  "context": {
    "alert": "db-order-prod-01 CPU 持续高于 92%"
  }
}
```

响应：

```json
{
  "model": "QwQ-32B",
  "message": "建议先核对告警时间线、最近变更、慢 SQL 和数据库 CPU 指标。"
}
```

## Python AI Service

默认监听：

```text
http://localhost:8090
```

启动命令：

```bash
cd services/ai-python
~/.pyenv/versions/3.11.3/bin/python3 -m venv .venv
.venv/bin/pip install -r requirements.txt
.venv/bin/python app/main.py
```
