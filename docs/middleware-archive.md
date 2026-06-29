# 中间件归档

## 归档范围

本文件记录 AIOps CMDB 项目当前和后续计划使用的中间件。

当前原则：
- MVP 阶段只装必要中间件。
- 后续按数据量、实时性和 AI 能力逐步引入。
- 不在第一版引入过重组件，避免系统还没成型就被运维复杂度拖慢。

## 当前必须安装

### PostgreSQL + pgvector

用途：
- 主数据库。
- 存储资产、关系、告警、变更、知识库元数据、诊断任务、诊断结果、模型配置、审计日志。
- 使用 JSONB 存储灵活 metadata。
- 使用关系表 `asset_relations` 模拟第一版图谱关系。
- 使用 pgvector 预留 RAG/知识库向量检索能力。

当前初始化脚本：

```text
db/init/001_init.sql
```

要求：
- PostgreSQL 16+
- pgvector 扩展可用
- pgcrypto 扩展可用

推荐 Docker 镜像：

```text
pgvector/pgvector:pg16
```

### Redis

用途：
- 缓存。
- 诊断任务状态。
- 接口限流。
- SSE/WebSocket 连接状态。
- 后续异步任务队列 broker。

第一版可以先用于：
- 保存短期任务状态。
- 保存幂等请求临时锁。
- 缓存模型健康检查结果。

后续可扩展为：
- Go Asynq 的 Redis backend。
- Python Celery/Dramatiq 的 broker。

推荐版本：

```text
Redis 7+
```

### vLLM

用途：
- 本地大模型推理服务。
- 承载 QwQ-32B。
- 提供 OpenAI-compatible API 给 Python AI 服务调用。

默认接口：

```text
http://localhost:8000/v1
```

默认模型名：

```text
qwq-32b
```

说明：
- vLLM 通常依赖 GPU 环境。
- 不一定和普通中间件放在同一个 Docker Compose 中。
- 可以先独立启动，Go/Python 通过配置连接。

## 第二阶段建议引入

### Prometheus

用途：
- 指标查询。
- CPU、内存、磁盘、网络、接口延迟、QPS、错误率等时序指标。
- AI 诊断时查询告警相关时间窗口内的指标上下文。

第一阶段可以先不自建时序库。

建议策略：

```text
先接 Prometheus 查询，不自己存大量时序数据。
```

### MinIO

用途：
- 对象存储。
- SOP 附件。
- 故障报告附件。
- 导入文件。
- 截图。
- 日志片段归档。

第一版可以先使用本地文件系统，后续换 MinIO。

### Asynq / Celery / Dramatiq

用途：
- 异步 AI 诊断。
- 知识库向量化。
- 批量资产同步。
- 故障报告生成。
- 通知推送。

由于主后端计划用 Go，优先建议：

```text
Go + Asynq + Redis
```

Python AI 服务第一版先同步 HTTP 调用，后续模型任务变慢或并发增多后再接任务队列。

## 第三阶段建议引入

### VictoriaMetrics

用途：
- Prometheus 长期指标存储。
- 容量趋势。
- 健康评分历史。
- 长周期性能分析。

引入时机：
- Prometheus 本地存储保留周期不够。
- 需要跨月/跨季度趋势分析。
- 指标数据量明显增长。

### Loki 或 ClickHouse

用途：
- 日志和事件分析。

选择建议：
- Loki：适合 Kubernetes/运维日志，和 Prometheus/Grafana 生态贴合。
- ClickHouse：适合高吞吐事件、审计、日志和聚合分析。

当前倾向：

```text
Loki 用于日志。
ClickHouse 后续用于事件和审计分析。
```

实际可以二选一，避免过早复杂化。

### Neo4j

用途：
- 复杂资产关系图谱。
- 多跳影响面分析。
- 根因路径查询。
- 服务依赖图。
- 关系推理。

第一版不引入。

第一版替代方案：

```text
PostgreSQL assets + asset_relations
```

引入条件：
- 多跳依赖查询变复杂。
- PostgreSQL 关系表查询性能不足。
- 需要复杂路径解释和根因关联图。

### OpenSearch / Elasticsearch

用途：
- 全文检索。
- 搜索资产、告警、SOP、故障案例、日志片段。

第一版可以先用 PostgreSQL：
- `ILIKE`
- trigram
- full text search

后续搜索复杂后再引入 OpenSearch。

## 第四阶段再考虑

### Redpanda / Kafka

用途：
- 大规模事件流。
- 告警流实时接入。
- 多采集器上报。
- 资产变更事件广播。
- 日志/事件流多消费者处理。
- 事件回放。
- 削峰填谷。

当前倾向：

```text
Redpanda
```

原因：
- Kafka API 兼容。
- 运维相对轻。
- 单机和小集群体验更友好。

MVP 不需要。

### Qdrant / Milvus

用途：
- 专用向量数据库。
- 更大规模知识库/RAG。
- 更复杂向量检索。

第一版使用：

```text
PostgreSQL + pgvector
```

只有当 pgvector 不够用时，再考虑 Qdrant 或 Milvus。

### Jaeger / Tempo

用途：
- 分布式链路追踪。
- Go API、Python AI 服务、任务队列之间的调用链分析。

引入时机：
- 服务拆分后排查链路耗时困难。
- 异步任务增多。
- 需要可观测性治理。

### Consul / etcd

用途：
- 服务发现。
- 配置中心。

MVP 不需要。

如果后续上 Kubernetes，可以优先使用 Kubernetes 原生服务发现和 ConfigMap/Secret。

## 引入阶段总览

### MVP

必须安装：

```text
PostgreSQL + pgvector
Redis
vLLM + QwQ-32B
```

用途：
- 跑通资产、告警、关系、AI 诊断闭环。

### 第二阶段

建议引入：

```text
Prometheus
MinIO
Asynq 或 Celery/Dramatiq
```

用途：
- 指标上下文。
- 文件/附件存储。
- 异步任务。

### 第三阶段

建议引入：

```text
VictoriaMetrics
Loki 或 ClickHouse
Neo4j
OpenSearch
```

用途：
- 长期指标。
- 日志/事件分析。
- 复杂图谱。
- 全文检索。

### 第四阶段

按规模引入：

```text
Redpanda 或 Kafka
Qdrant 或 Milvus
Jaeger 或 Tempo
Consul 或 etcd
```

用途：
- 大规模事件流。
- 专用向量检索。
- 链路追踪。
- 服务发现/配置中心。

## 当前安装清单

现在准备安装：

```text
PostgreSQL 16 + pgvector
Redis 7
vLLM + QwQ-32B
```

建议先用 Docker Compose 管理：

```text
postgres
redis
```

vLLM 可独立启动。

## 中间件和服务关系

```text
Frontend
  -> Go API
      -> PostgreSQL
      -> Redis
      -> Python AI Service
            -> vLLM/QwQ-32B
            -> PostgreSQL/pgvector
            -> Redis
```

后续：

```text
Prometheus -> Go/Python 查询指标
MinIO -> Go 管理附件
Neo4j -> Python/Go 查询影响面
OpenSearch -> Go/Python 搜索知识和日志
Redpanda/Kafka -> 采集器/告警/事件流
```

## 设计约束

- 不把 PostgreSQL 当作海量时序库。
- 不在 MVP 引入 Kafka/Redpanda。
- 不在 MVP 引入 Neo4j。
- 不在 MVP 引入专用向量库。
- 所有中间件引入都要能解释它解决的具体问题。
- 所有数据库初始化 SQL 必须幂等。
