# AI 任务队列归档

## 归档范围

本文记录 AIOps CMDB 后续 AI 诊断、巡检、对话和报告生成的任务队列设计讨论。

核心结论：
- AI 诊断摘要是业务结果，落 PostgreSQL。
- 消息队列承载任务事件，不作为最终数据存储。
- 告警诊断和巡检诊断需要区分生命周期。
- 第一阶段优先使用 Redis Stream，后续量大再迁 Kafka。

## 消息分类

### 告警诊断消息

事件名：

```text
ai.alert.diagnosis.requested
```

特点：
- 事件驱动。
- 来源是真实告警、人工点击、工单升级。
- 每次任务都要可追溯、可审计、可复盘。
- 不建议被后续消息覆盖。
- 同一告警可以重复诊断，但需要轮次或版本。

建议：

```text
replaceable = false
idempotency_key = alert_id + diagnosis_round
```

示例：

```text
alert-db-cpu:round-001
```

### 巡检诊断消息

事件名：

```text
ai.inspection.diagnosis.requested
```

特点：
- 周期驱动。
- 来源是每日、每小时或固定窗口巡检。
- 同一对象、同一时间窗口内可以替换旧任务。
- 重点是最新风险状态，不是每条都长期审计。
- 可以合并、去重、跳过或覆盖。

建议：

```text
replaceable = true
idempotency_key = inspection_type + target_id + time_window
```

示例：

```text
daily-health:order-service:2026-06-23
redis-capacity:redis-cart-prod:2026-06-23-11
```

### 模型对话消息

事件名：

```text
ai.chat.requested
```

特点：
- 用户交互驱动。
- 对话正文作为业务数据保存。
- 队列只用于异步模型调用和结果回写。
- 不建议替换。

建议：

```text
replaceable = false
```

### 报告生成消息

事件名：

```text
ai.report.requested
```

特点：
- 由诊断结果、人工操作或故障复盘触发。
- 结果可以保存为报告记录或对象存储附件。
- 不建议替换，除非显式重新生成新版本。

建议：

```text
replaceable = false
```

## 技术栈和中间件

第一阶段：

```text
Go API
Python Worker
PostgreSQL
Redis
Redis Stream
vLLM / QwQ-32B
React / Vite
```

建议同时预留：

```text
MinIO
Prometheus
Grafana
```

暂不建议第一阶段直接上 Kafka。Redis Stream 更适合当前阶段：
- 已经计划使用 Redis。
- 部署简单。
- 支持消费者组。
- 支持 pending 消息。
- 支持 ack/retry。
- 足够承载初期 AI 任务队列。

后续如果任务量大、事件流保留周期长、消费者组复杂，再迁移 Kafka。

## 存储和队列边界

PostgreSQL 存最终事实：
- 任务状态。
- 诊断摘要。
- 巡检结果。
- 对话记录。
- 报告元数据。
- 审计流水。

Redis Stream 存任务事件：
- 轻量任务消息。
- task_id。
- task_type。
- idempotency_key。
- target_type。
- target_id。
- created_at。

不建议把完整诊断摘要或完整对话正文只存消息队列。

## 推荐任务表

```text
ai_tasks
- id
- task_type
- replaceable
- idempotency_key
- target_type
- target_id
- status
- priority
- payload jsonb
- result_ref
- error_message
- created_at
- updated_at
```

任务类型：

```text
alert_diagnosis
inspection_diagnosis
chat
report
```

替换规则：

```text
alert_diagnosis.replaceable = false
inspection_diagnosis.replaceable = true
chat.replaceable = false
report.replaceable = false
```

## 推荐结果表

```text
ai_diagnosis_results
- id
- task_id
- alert_id
- asset_id
- model
- summary
- root_cause
- impact_scope
- suggested_actions
- confidence
- raw_response_uri
- created_at
```

```text
ai_inspection_results
- id
- task_id
- inspection_type
- target_type
- target_id
- time_window
- risk_level
- summary
- suggested_actions
- created_at
```

```text
ai_chat_sessions
- id
- title
- related_alert_id
- related_asset_id
- model_provider
- model_name
- status
- created_by
- created_at
- updated_at
```

```text
ai_chat_messages
- id
- session_id
- role
- content
- raw_content
- metadata jsonb
- latency_ms
- status
- created_at
```

## 推荐流程

### 开始诊断

正式版本中，“开始诊断”不应该只诊断一条告警，也不应该随机取第一条告警。

定义：

```text
开始诊断 = 消费告警队列 / 告警表中的待诊断告警
          → 聚合关联资产、指标、变更、SOP、历史相似故障
          → 形成 diagnosis_case
          → 触发 AI 诊断任务
          → 展示综合诊断摘要
```

推荐链路：

```text
监控 / 日志 / 巡检系统检测出告警
  ↓
Collector / Go API 写入 PostgreSQL alerts
  ↓
发布 MQ：alert.detected
  ↓
告警聚合器消费 alert.detected
  ↓
按时间窗口、资产、服务、拓扑关系聚合成 diagnosis_case
  ↓
用户点击“开始诊断”
  ↓
Go API 查询或认领一个 open diagnosis_case
  ↓
拉取 case 下所有 alert events
  ↓
补充 CMDB 资产、依赖关系、最近变更、指标曲线、SOP
  ↓
生成 AI diagnosis prompt/context
  ↓
发布 ai.diagnosis.requested
  ↓
Python Worker 调用 QwQ-32B
  ↓
落库 diagnosis_result
  ↓
前端展示 AI 诊断摘要
```

这里需要两个层次的队列。

#### 告警事件队列

队列名：

```text
alerts.detected
```

用途：
- 收集所有监控、日志、巡检系统检测出来的告警事实。
- 不直接触发模型。
- 交给聚合器按窗口和拓扑关系归并。

示例消息：

```json
{
  "alert_id": "alert-db-cpu",
  "source": "prometheus",
  "level": "P1",
  "asset_id": "db-order-prod-01",
  "service": "order-service",
  "title": "CPU 持续高于 92%",
  "timestamp": "2026-06-23T12:10:00+08:00"
}
```

#### AI 诊断任务队列

队列名：

```text
ai.diagnosis.requested
```

用途：
- 承载已经聚合完成的诊断任务。
- 让 Python Worker 调用模型并生成诊断结果。

示例消息：

```json
{
  "task_id": "diag-task-xxx",
  "case_id": "case-order-service-20260623-1210",
  "alert_ids": ["alert-db-cpu", "alert-payment-p95"],
  "target_service": "order-service",
  "time_window": "2026-06-23T12:00:00+08:00/2026-06-23T12:15:00+08:00"
}
```

推荐数据表：

```text
alerts
- id
- source
- level
- title
- asset_id
- service
- status
- detected_at
```

```text
diagnosis_cases
- id
- case_key
- target_type
- target_id
- time_window_start
- time_window_end
- status
- alert_count
- summary
- created_at
```

```text
diagnosis_case_alerts
- case_id
- alert_id
```

```text
ai_tasks
- id
- task_type
- case_id
- status
- payload jsonb
```

前端按钮语义：

```text
开始诊断：
1. 查询是否有 open diagnosis_case
2. 没有则基于未诊断告警创建一个 case
3. 发布 ai.diagnosis.requested
4. 前端进入“诊断中”
5. 完成后展示综合 AI 摘要
```

### 告警诊断

```text
告警触发 / 用户点击开始诊断
  ↓
Go API 创建 ai_tasks，status=pending
  ↓
Go API 发布 Redis Stream 事件
  ↓
Python Worker 消费任务
  ↓
Python Worker 调用 vLLM
  ↓
Python Worker 清理 <think> 等非展示内容
  ↓
Python Worker 写回 ai_diagnosis_results
  ↓
Python Worker 更新 ai_tasks，status=success/failed
  ↓
前端查询或订阅任务状态并展示干净摘要
```

### 巡检诊断

```text
定时任务生成巡检请求
  ↓
按 inspection_type + target_id + time_window 生成幂等键
  ↓
如果旧任务 pending 且 replaceable=true，则覆盖或取消旧任务
  ↓
发布 Redis Stream 事件
  ↓
Python Worker 消费并生成最新巡检摘要
  ↓
写回 ai_inspection_results
```

## 第一阶段最小实现

建议先实现：

```text
1. ai_tasks 表
2. ai_diagnosis_results 表
3. Redis Stream: ai.tasks
4. Go: POST /api/diagnosis/tasks
5. Go: GET /api/diagnosis/tasks/:id
6. Go: GET /api/diagnosis/results/:task_id
7. Python Worker: 消费 alert_diagnosis / inspection_diagnosis
```

前端交互：

```text
点击开始诊断
  ↓
创建任务 pending
  ↓
前端轮询 task 状态
  ↓
完成后展示干净 AI 诊断摘要
```

## 保留策略

热数据：
- PostgreSQL 保存最近 30-90 天任务、对话和诊断结果。

冷归档：
- 过期对话正文、原始模型响应、报告附件归档到 MinIO/NAS。
- PostgreSQL 长期保留摘要、索引和 archive_uri。

建议：

```text
原始对话：PostgreSQL 保留 90 天
诊断摘要：PostgreSQL 保留 1-3 年
冷归档：对象存储保留 1 年或按合规要求
失败请求日志：保留 7-30 天
```
