# Python AI Service

This service owns AI-oriented capabilities for AIOps CMDB.

## Responsibilities

- Call local vLLM/QwQ-32B.
- Build diagnosis prompts.
- Return structured diagnosis results to the Go API.
- Provide placeholders for impact analysis, report generation, and knowledge search.

## Run

```bash
/Users/hualei/.pyenv/versions/3.11.3/bin/python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --host 0.0.0.0 --port 8090
```

The project Python runtime is `/Users/hualei/.pyenv/versions/3.11.3/bin/python3`.

By default it runs in mock mode:

```bash
AI_MOCK_MODE=true
```

Default config file:

```text
config.yml
```

Override config path:

```bash
AIOPS_AI_CONFIG=/path/to/config.yml uvicorn app.main:app --host 0.0.0.0 --port 8090
```

To call vLLM:

```bash
AI_MOCK_MODE=false
VLLM_BASE_URL=http://localhost:8000/v1
VLLM_MODEL=qwq-32b
VLLM_API_KEY=EMPTY
```
