# AIOps CMDB

AIOps CMDB 是一个面向运维资产、云资源、告警聚合和 AI 诊断任务的控制台。项目当前包含 React 前端、Go API 服务、Python AI 服务、PostgreSQL 持久化和 Redis Stream 诊断队列。

## 功能概览

- **总览驾驶舱**
  - 展示已同步资产、云账号、需关注资产和诊断任务统计。
  - 从真实资产快照生成异常信号，不再使用演示资产。
  - 点击“开始诊断”会扫描全量资产范围，并把触发异常的资产批量转成诊断任务。

- **诊断任务**
  - 诊断任务持久化到 PostgreSQL。
  - 开始诊断后写入 Redis Stream：`aiops:diagnosis-tasks`。
  - Go worker 消费队列，补齐诊断对象、证据链、采集状态，再调用 Python AI 服务。
  - 页面展示诊断对象、诊断链路、证据链、AI 初步判断、影响范围、下一步动作和置信度。
  - 批量诊断会提示扫描范围、触发诊断资产、新建/复用/入队任务清单。

- **资产管理**
  - 支持阿里云账号保存、AK/SK 测试、账号重命名。
  - 支持同步阿里云 ECS、RDS、云解析 DNS 域名和解析记录。
  - 支持本地资产手动录入、CSV 导入、删除。
  - 资产写入 PostgreSQL，后续启动直接从数据库读取。

- **阿里云监控聚合**
  - 支持读取 CloudMonitor 监控规则和近 24 小时告警事件。
  - 聚合云告警事件、资产状态、DNS 状态，生成诊断上下文。

- **模型设置**
  - 支持前端修改模型 Provider、Name、Model、Base URL、API Key、超时和流式开关。
  - 模型配置写入 PostgreSQL。
  - 支持测试 Python AI 服务和 vLLM/OpenAI-compatible 模型服务。

- **中间件检查**
  - Go API 可检查 PostgreSQL、Redis、Python AI 服务状态。

## 页面截图

### 总览

![总览](docs/images/overview.png)

总览页展示真实资产统计、异常资产信号和 AI 诊断摘要入口。“开始诊断”会按当前异常资产批量创建诊断任务。

### 诊断任务

![诊断任务](docs/images/diagnosis-tasks.png)

诊断任务页展示队列状态、任务列表、诊断对象、证据链路、AI 结论和任务内追问。

### 资产

![资产](docs/images/assets.png)

资产页展示云账号目录、ECS/RDS、DNS、本地资产和同步状态。阿里云账号支持测试 AK/SK、同步 ECS、同步 RDS、同步 DNS。

### 模型设置

![模型设置](docs/images/model-settings.png)

模型设置页用于查看和修改 vLLM/OpenAI-compatible 模型配置，并测试模型连接和中间件连接。

## 技术栈

### 前端

- React 18
- TypeScript 5
- Vite 6
- lucide-react 图标
- 原生 CSS 科技风控制台界面

### Go API

- Go 1.22
- Gin HTTP 框架
- PostgreSQL/pgx
- Redis Stream：`github.com/redis/go-redis/v9`
- 阿里云 RPC API 签名调用

### Python AI 服务

- Python 3.11
- FastAPI
- Uvicorn
- OpenAI Python SDK
- PyYAML

### 中间件

- PostgreSQL 16
- Redis 7
- 可选 Docker Compose
- vLLM 或任意 OpenAI-compatible `/v1` 模型服务

## 本地版本参考

当前开发环境验证过：

```bash
node -v
# v22.22.0

go version
# go version go1.22.12 darwin/amd64

/Users/hualei/.pyenv/versions/3.11.3/bin/python3 --version
# Python 3.11.3

docker --version
# Docker version 27.4.0
```

推荐最低版本：

- Node.js 20+
- Go 1.22+
- Python 3.11+
- PostgreSQL 16+
- Redis 7+

## 目录结构

```text
.
├── config/                    # 示例配置，不提交真实密钥
├── db/init/                   # PostgreSQL 幂等初始化 SQL
├── docker/                    # PostgreSQL / Redis docker-compose
├── docs/                      # 项目归档和截图
├── examples/                  # 示例导入文件
├── services/
│   ├── api-go/                # Go API + worker
│   └── ai-python/             # Python AI 服务
├── src/                       # React 前端
├── package.json
└── README.md
```

## 配置文件

真实配置文件不会提交到 Git。请从示例复制：

```bash
cp config/api.example.yaml config/api.yaml
cp config/ai-python.example.yaml config/ai-python.yaml
cp config/api.example.yaml services/api-go/config.yml
cp config/ai-python.example.yaml services/ai-python/config.yml
```

### Go API 配置

`config/api.yaml` / `services/api-go/config.yml`：

```yaml
server:
  listen_addr: ":8080"

database:
  host: "127.0.0.1"
  port: 5432
  user: "postgres"
  password: "change-me"
  name: "appdb"
  ssl_mode: "disable"

redis:
  addr: "127.0.0.1:6379"
  password: ""
  db: 0

ai_service:
  base_url: "http://localhost:8090"

model:
  provider: "vllm"
  name: "QwQ-32B"
  base_url: "http://localhost:8000/v1"
  model: "QwQ-32B"
  api_key: "EMPTY"
  timeout_seconds: 120
  stream_enabled: true
```

### Python AI 配置

`config/ai-python.yaml` / `services/ai-python/config.yml`：

```yaml
server:
  host: "0.0.0.0"
  port: 8090

vllm:
  base_url: "http://localhost:8000/v1"
  api_key: "EMPTY"
  model: "QwQ-32B"

ai:
  mock_mode: false
  temperature: 0.2
  max_tokens: 2048
```

### 阿里云 AccessKey

本地可放置 `AccessKey.csv`，用于页面“从 AccessKey.csv 导入阿里云账号”。该文件已加入 `.gitignore`，不要提交。

CSV 格式：

```csv
AccessKey ID,AccessKey Secret
ALIYUN_ACCESS_KEY_ID,ALIYUN_ACCESS_KEY_SECRET
```

## 初始化数据库

SQL 是幂等的，可重复执行：

```bash
psql "host=127.0.0.1 port=5432 user=postgres dbname=appdb sslmode=disable" -f db/init/001_init.sql
```

如果使用项目 Go API 启动，服务会自动确保核心表结构存在。

## 启动中间件

使用 Docker Compose：

```bash
cd /Volumes/ssd/codex/cmdb
POSTGRES_PASSWORD=change-me REDIS_PASSWORD=change-me docker compose -f docker/docker-compose.yml up -d
```

默认端口：

- PostgreSQL：`15432 -> 5432`
- Redis：`16379 -> 6379`

## 启动服务

### 1. 启动 Go API

```bash
cd /Volumes/ssd/codex/cmdb/services/api-go
go run ./cmd/api
```

访问：

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/api/dashboard
```

### 2. 启动 Python AI 服务

首次安装依赖：

```bash
cd /Volumes/ssd/codex/cmdb/services/ai-python
/Users/hualei/.pyenv/versions/3.11.3/bin/python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

启动：

```bash
cd /Volumes/ssd/codex/cmdb/services/ai-python
/Users/hualei/.pyenv/versions/3.11.3/bin/python3 -m uvicorn app.main:app --host 0.0.0.0 --port 8090
```

访问：

```bash
curl http://localhost:8090/healthz
```

### 3. 启动前端

首次安装依赖：

```bash
cd /Volumes/ssd/codex/cmdb
npm install
```

启动：

```bash
cd /Volumes/ssd/codex/cmdb
npm run dev
```

访问：

```text
http://localhost:5173/
```

## 常用 API

```bash
# 健康检查
curl http://localhost:8080/healthz

# 总览
curl http://localhost:8080/api/dashboard

# 资产
curl http://localhost:8080/api/assets

# 阿里云账号
curl http://localhost:8080/api/cloud/aliyun/accounts

# 阿里云聚合诊断上下文
curl http://localhost:8080/api/cloud/aliyun/accounts/{accountId}/diagnosis-context

# 诊断任务列表
curl http://localhost:8080/api/diagnosis/tasks

# 创建诊断任务
curl -X POST http://localhost:8080/api/diagnosis/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"example","source":"manual","severity":"P2","priority":"P2","assetName":"example","alertContent":"example","context":{}}'

# 开始诊断任务
curl -X POST http://localhost:8080/api/diagnosis/tasks/{taskId}/start
```

## 诊断任务流程

```text
前端开始诊断
  -> Go API 创建/复用 diagnosis_task
  -> Go API 写入 Redis Stream aiops:diagnosis-tasks
  -> Go worker 消费任务
  -> worker 补齐 diagnosisObject / evidenceChain / collectionStatus
  -> Python AI 调用 vLLM/OpenAI-compatible 模型
  -> Go API 保存 report 到 PostgreSQL
  -> 前端展示诊断链路和 AI 摘要
```

## 验证命令

```bash
cd /Volumes/ssd/codex/cmdb/services/api-go
go test ./...
```

```bash
cd /Volumes/ssd/codex/cmdb/services/ai-python
/Users/hualei/.pyenv/versions/3.11.3/bin/python3 -m py_compile app/main.py
```

```bash
cd /Volumes/ssd/codex/cmdb
npm run check
npm run build
```

## 安全说明

- 不要提交 `AccessKey.csv`、真实 `config/*.yaml`、`services/*/config.yml`。
- 不要提交 PostgreSQL、Redis、模型服务的真实密码和 API Key。
- 当前本地版本直接保存云账号 Secret 到 PostgreSQL，生产环境建议接入 KMS/Vault 或字段级加密。
