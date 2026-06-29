# 后端架构归档

## 归档范围

本文件记录 AIOps CMDB 后端的初步架构决策。

核心结论：
- Go 负责主业务后端和对前端的统一 API。
- Python 负责 AI、RAG、模型调用、图计算和算法类能力。
- PostgreSQL 作为主数据库。
- Redis 用于缓存、任务状态和后续异步队列。
- vLLM/QwQ-32B 作为本地推理服务。
- Neo4j 预留，不进入第一版 MVP。

## 架构分层

整体结构：

```text
Frontend React
  ↓
Go Core API
  ↓
PostgreSQL / Redis
  ↓
Python AI Service
  ↓
vLLM QwQ-32B / pgvector / 后续 Neo4j
```

设计原则：
- 前端只调用 Go API。
- Go 统一处理鉴权、权限、审计、核心业务数据。
- Python 不直接暴露给前端。
- AI 相关能力通过内部接口由 Go 调用 Python。
- 第一版先用 HTTP 通信，后续再评估 gRPC 或消息队列。

## Go 主后端

### 主要职责

Go 负责稳定业务接口：
- 用户认证
- 权限控制
- 资产管理
- 资产关系管理
- 告警管理
- 变更记录
- 知识库文档元数据
- 模型配置管理
- AI 诊断任务编排
- 审计日志
- SSE/WebSocket 推送
- 对前端提供统一 API

### 推荐技术栈

```text
Go 1.22+
Gin
sqlc
PostgreSQL
Redis
JWT
Zap 或 Zerolog
Swagger / OpenAPI
Docker Compose
```

### Gin vs Fiber

初步倾向：

```text
Gin
```

原因：
- 社区成熟。
- 资料多。
- 中间件生态稳定。
- 更适合第一版快速落地。

### sqlc vs GORM

初步倾向：

```text
sqlc
```

原因：
- SQL 可控。
- 类型安全。
- 性能稳定。
- 适合 CMDB 这种查询会逐渐复杂的系统。
- 避免 ORM 在复杂关系查询时隐藏过多细节。

如果第一版想极快开发，也可以临时用 GORM；但长期更推荐 sqlc。

## Python AI 服务

### 主要职责

Python 负责 AI 和计算密集能力：
- vLLM 调用
- QwQ-32B 推理
- Prompt 组装
- 告警诊断
- 影响面分析
- RAG 检索
- 知识库向量化
- 故障报告生成
- 后续图计算
- 后续 Neo4j 查询
- 告警聚类
- 异常检测

### 推荐技术栈

```text
Python 3.11+
FastAPI
OpenAI SDK
Pydantic
asyncpg 或 SQLAlchemy
pgvector
Redis
Celery / Dramatiq
```

第一版可以先不用 Celery/Dramatiq。模型响应变慢或任务变多后，再引入异步任务队列。

### vLLM 调用

本地模型：

```text
QwQ-32B
```

推理服务：

```text
vLLM OpenAI-compatible API
```

默认地址：

```text
http://localhost:8000/v1
```

Python 调用方式：

```python
from openai import OpenAI

client = OpenAI(
    base_url="http://localhost:8000/v1",
    api_key="EMPTY",
)
```

## 服务边界

### 前端调用 Go

前端只访问 Go API：

```text
/api/assets
/api/relations
/api/alerts
/api/changes
/api/knowledge
/api/diagnoses
/api/model-settings
```

### Go 调用 Python

Python 内部接口建议：

```text
POST /internal/ai/diagnose
POST /internal/ai/impact
POST /internal/ai/report
POST /internal/ai/knowledge/search
POST /internal/ai/model/test
```

Go 对前端暴露的接口示例：

```text
POST /api/alerts/:id/diagnose
```

内部流程：

```text
前端 -> Go -> Python AI Service -> vLLM -> Python -> Go -> 前端
```

## 数据写入边界

推荐策略：

```text
Go 统一写核心业务数据。
Python 返回 AI 结果给 Go。
Go 负责最终入库。
```

原因：
- 权限更统一。
- 审计更清晰。
- 数据一致性更好。
- 前端只需要理解一个后端入口。

允许例外：
- Python 可以写 AI 任务中间缓存。
- Python 可以写向量索引或 AI 专用表。
- 这些写入不应绕过核心业务审计。

## 主数据库

第一版使用：

```text
PostgreSQL
```

原因：
- JSONB 适合存储资产 metadata。
- 关系表可以先模拟图谱。
- pgvector 可以承载第一版 RAG。
- 事务能力强。
- 后续迁移 Neo4j 时可以从关系表同步。

## 核心数据模型草案

### assets

资产表。

字段草案：

```text
id
type
name
environment
owner
status
metadata JSONB
created_at
updated_at
```

### asset_relations

资产关系表。

字段草案：

```text
id
source_asset_id
target_asset_id
relation_type
weight
metadata JSONB
created_at
updated_at
```

### alerts

告警表。

字段草案：

```text
id
level
title
source
asset_id
app_name
status
raw_payload JSONB
first_seen_at
last_seen_at
created_at
updated_at
```

### changes

变更记录表。

字段草案：

```text
id
title
asset_id
app_name
operator
change_type
started_at
ended_at
metadata JSONB
created_at
updated_at
```

### knowledge_docs

知识库文档表。

字段草案：

```text
id
type
title
content
tags
related_asset_id
indexed_at
created_at
updated_at
```

向量字段可以放在同表，也可以拆到独立表：

```text
knowledge_doc_chunks
- id
- doc_id
- chunk_text
- embedding vector
- metadata JSONB
```

### diagnoses

AI 诊断结果表。

字段草案：

```text
id
alert_id
model
context_snapshot JSONB
result_json JSONB
confidence
created_at
```

### diagnosis_tasks

AI 诊断任务表。

字段草案：

```text
id
alert_id
status
request_payload JSONB
error_message
started_at
finished_at
created_at
updated_at
```

## AI 诊断链路

同步版本流程：

```text
1. 前端点击“开始诊断”
2. Go 接收 /api/alerts/:id/diagnose
3. Go 查询告警详情
4. Go 查询相关资产
5. Go 查询上下游依赖
6. Go 查询最近变更
7. Go 查询相关知识库元数据
8. Go 调用 Python /internal/ai/diagnose
9. Python 组装 Prompt
10. Python 调用 vLLM/QwQ-32B
11. Python 返回结构化诊断结果
12. Go 保存 diagnoses
13. Go 返回前端
```

异步版本流程：

```text
1. 前端创建诊断任务
2. Go 写入 diagnosis_tasks
3. Go 投递任务或调用 Python
4. Python 执行 AI 推理
5. Python 返回结果给 Go
6. Go 更新任务状态和诊断结果
7. 前端通过轮询、SSE 或 WebSocket 获取状态
```

第一版建议：

```text
先做同步 HTTP。
超时时间设置为 60-120 秒。
后续再改异步任务。
```

## AI 诊断输出格式

建议 Python 返回结构化 JSON：

```json
{
  "summary": "告警摘要",
  "impact": "影响范围",
  "possible_causes": [],
  "check_steps": [],
  "related_changes": [],
  "related_sops": [],
  "suggested_owner": "",
  "confidence": "medium"
}
```

Go 保存完整结果到 `diagnoses.result_json`。

## Neo4j 规划

Neo4j 不进入第一版 MVP。

第一版先使用 PostgreSQL 关系表：

```text
assets
asset_relations
```

后续当出现以下需求时再引入 Neo4j：
- 多跳依赖查询变复杂。
- 影响面分析性能不足。
- 需要复杂路径推理。
- 需要可视化图谱查询。
- 需要根因关联图。

迁移策略：
- PostgreSQL 保持主数据。
- Neo4j 作为关系分析层。
- 从 `assets` 和 `asset_relations` 同步节点和边。

## 项目目录建议

```text
cmdb/
  web/
    # React 前端，后续可从当前 src/ 迁入
  services/
    api-go/
      # Go 主后端
    ai-python/
      # Python AI 服务
  deployments/
    docker-compose.yml
  docs/
    frontend-design.md
    frontend-archive.md
    backend-archive.md
```

当前前端还在仓库根目录，后续进入多服务架构时建议迁移到 `web/`。

## MVP 范围

第一版后端目标：
- Go API 服务能启动。
- PostgreSQL schema 初版可迁移。
- 支持资产 CRUD。
- 支持关系 CRUD。
- 支持告警 CRUD。
- 支持模型配置读取/保存。
- Python AI 服务能调用 vLLM。
- Go 能通过内部接口调用 Python 诊断告警。
- 诊断结果能保存并返回前端。

第一版不做：
- Neo4j
- Kafka
- 复杂权限模型
- 多租户
- 自动采集 Agent
- 完整 RAG 管道
- 告警聚类算法

## 后续阶段

### 第二阶段：知识库和 RAG

- 增加文档导入。
- 增加文档切片。
- 使用 pgvector 存储 embedding。
- 诊断时检索 SOP 和故障案例。
- 前端显示 AI 诊断证据来源。

### 第三阶段：异步任务和实时推送

- 引入 Redis 任务状态。
- 引入 Celery/Dramatiq 或 Go 队列方案。
- 支持 SSE/WebSocket 推送诊断进度。
- 支持长任务取消和重试。

### 第四阶段：图谱增强

- 引入 Neo4j。
- 支持多跳影响面分析。
- 支持路径解释。
- 支持根因候选排序。
- 前端接入 React Flow 或 Cytoscape.js。

### 第五阶段：采集和自动化

- 接入 Prometheus/Zabbix。
- 接入 Kubernetes。
- 接入云厂商 API。
- 接入发布/变更系统。
- 支持自动发现资产和关系。
