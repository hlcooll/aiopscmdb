# 运行环境归档

## 当前本机环境

当前在本机 shell 中检测到的版本：

```text
Go:      go1.22.12 darwin/amd64
Python:  Python 3.9.13 (`python3`)
Node.js: v22.22.0
npm:     11.13.0
```

Python 3.11 环境路径：

```text
/Users/hualei/.pyenv/versions/3.11.3/bin/python3
```

## 项目建议版本

### Go

当前后端 Go 服务使用：

```text
Go 1.22+
```

当前本机版本满足要求：

```text
go1.22.12
```

对应模块：

```text
services/api-go
```

验证命令：

```bash
cd services/api-go
go test ./...
go build ./cmd/api
```

### Python

当前 shell 默认版本：

```text
Python 3.9.13
```

项目使用版本：

```text
Python 3.11.3
/Users/hualei/.pyenv/versions/3.11.3/bin/python3
```

项目推荐版本：

```text
Python 3.11+
```

原因：
- FastAPI/Pydantic 生态对 3.11+ 支持更好。
- AI/RAG 相关依赖通常更推荐 3.10/3.11+。
- 性能和类型语法更好。

当前 `services/ai-python` 代码仍保持 Python 3.9 兼容，但后续运行和依赖安装优先使用 Python 3.11。

对应模块：

```text
services/ai-python
```

验证命令：

```bash
python3 -m py_compile services/ai-python/app/main.py services/ai-python/app/config_loader.py
```

启动命令：

```bash
cd services/ai-python
/Users/hualei/.pyenv/versions/3.11.3/bin/python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --host 0.0.0.0 --port 8090
```

### Node.js

当前前端环境：

```text
Node.js v22.22.0
npm 11.13.0
```

当前版本满足前端原型运行需求。

对应模块：

```text
根目录 React/Vite 前端
```

验证命令：

```bash
npm run check
npm run build
```

启动命令：

```bash
npm run dev
```

## 中间件建议版本

### PostgreSQL

建议：

```text
PostgreSQL 16+
pgvector 0.8+
```

当前 Docker Compose 使用镜像：

```text
registry.cn-shanghai.aliyuncs.com/tsny_static_tool/pgvector:0.8.0-pg16
```

### Redis

建议：

```text
Redis 7+
```

当前 Docker Compose 使用镜像：

```text
registry.cn-shanghai.aliyuncs.com/tsny_static_tool/redis:7.0.10
```

### vLLM

建议：

```text
vLLM 兼容 OpenAI API
QwQ-32B
```

默认配置：

```text
VLLM_BASE_URL=http://localhost:8000/v1
VLLM_MODEL=qwq-32b
VLLM_API_KEY=EMPTY
```

## 配置文件

Go API：

```text
services/api-go/config.yml
```

Python AI：

```text
services/ai-python/config.yml
```

也可通过环境变量指定：

```text
AIOPS_API_CONFIG=/path/to/config.yml
AIOPS_AI_CONFIG=/path/to/config.yml
```

## 当前兼容性说明

- Go 服务按 Go 1.22 编写。
- Python 服务当前兼容 Python 3.9.13，但项目运行使用 Python 3.11.3。
- 后续如果引入更复杂 AI/RAG 依赖，默认按 Python 3.11+ 维护。
- 前端使用 Node.js 22 和 npm 11 已验证通过。
