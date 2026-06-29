from typing import Any, Optional

from fastapi import FastAPI, HTTPException
from openai import OpenAI
from pydantic import BaseModel, Field

try:
    from .config_loader import (
        get,
        get_bool_env,
        get_env,
        get_float_env,
        get_int_env,
        load_config,
    )
except ImportError:
    from config_loader import (
        get,
        get_bool_env,
        get_env,
        get_float_env,
        get_int_env,
        load_config,
    )

class AlertPayload(BaseModel):
    id: str
    level: str
    title: str
    source: str
    app: Optional[str] = None
    owner: Optional[str] = None
    asset_id: Optional[str] = None
    raw: Optional[str] = None


class DiagnoseRequest(BaseModel):
    alert: AlertPayload
    context: dict[str, Any] = Field(default_factory=dict)


class DiagnosisStep(BaseModel):
    kind: str
    title: str
    content: str
    active: bool = False


class DiagnosisResponse(BaseModel):
    model: str
    streaming: bool
    steps: list[DiagnosisStep]
    relatedChanges: list[str]
    relatedSops: list[str]
    suggestedOwner: str
    confidence: str
    contextSnapshot: dict[str, Any]
    generatedReport: Optional[str] = None


class ChatMessage(BaseModel):
    role: str
    content: str


class ChatRequest(BaseModel):
    messages: list[ChatMessage]
    context: dict[str, Any] = Field(default_factory=dict)


class ChatResponse(BaseModel):
    model: str
    message: str


CONFIG = load_config()
VLLM_BASE_URL = get_env("VLLM_BASE_URL", get(CONFIG, "vllm.base_url", "http://localhost:8000/v1"))
VLLM_API_KEY = get_env("VLLM_API_KEY", get(CONFIG, "vllm.api_key", "EMPTY"))
VLLM_MODEL = get_env("VLLM_MODEL", get(CONFIG, "vllm.model", "qwq-32b"))
AI_MOCK_MODE = get_bool_env("AI_MOCK_MODE", bool(get(CONFIG, "ai.mock_mode", True)))
AI_TEMPERATURE = get_float_env("AI_TEMPERATURE", float(get(CONFIG, "ai.temperature", 0.2)))
AI_MAX_TOKENS = get_int_env("AI_MAX_TOKENS", int(get(CONFIG, "ai.max_tokens", 2048)))

app = FastAPI(title="AIOps CMDB AI Service", version="0.1.0")


@app.get("/healthz")
def healthz() -> dict[str, str]:
    return {"status": "ok", "service": "ai-python"}


@app.post("/internal/ai/model/test")
def model_test() -> dict[str, Any]:
    try:
        client = OpenAI(base_url=VLLM_BASE_URL, api_key=VLLM_API_KEY)
        models = client.models.list()
        model_ids = [item.id for item in models.data]
        return {
            "online": True,
            "baseUrl": VLLM_BASE_URL,
            "model": VLLM_MODEL,
            "availableModels": model_ids,
        }
    except Exception as exc:
        return {
            "online": False,
            "baseUrl": VLLM_BASE_URL,
            "model": VLLM_MODEL,
            "error": str(exc),
        }


@app.post("/internal/ai/diagnose", response_model=DiagnosisResponse)
def diagnose(req: DiagnoseRequest) -> DiagnosisResponse:
    prompt = build_prompt(req)
    llm_text = call_vllm(prompt)
    return to_structured_response(req, llm_text)


@app.post("/internal/ai/chat", response_model=ChatResponse)
def chat(req: ChatRequest) -> ChatResponse:
    if AI_MOCK_MODE:
        raise HTTPException(status_code=503, detail="model chat is unavailable while AI_MOCK_MODE is true")

    client = OpenAI(base_url=VLLM_BASE_URL, api_key=VLLM_API_KEY)
    messages = [
        {"role": "system", "content": "你是一个严谨的 AIOps CMDB 运维助手，回答要简洁、可执行。"},
        {"role": "system", "content": f"当前诊断上下文: {req.context}"},
    ]
    messages.extend({"role": item.role, "content": item.content} for item in req.messages)
    completion = client.chat.completions.create(
        model=VLLM_MODEL,
        messages=messages,
        temperature=AI_TEMPERATURE,
        max_tokens=AI_MAX_TOKENS,
    )
    return ChatResponse(model=VLLM_MODEL, message=completion.choices[0].message.content or "")


@app.post("/internal/ai/impact")
def impact(req: DiagnoseRequest) -> dict[str, Any]:
    return {
        "alertId": req.alert.id,
        "impact": [],
        "depth": 0,
        "confidence": "low",
    }


@app.post("/internal/ai/report")
def report(req: DiagnoseRequest) -> dict[str, Any]:
    return {
        "alertId": req.alert.id,
        "title": f"{req.alert.title} 故障报告草稿",
        "sections": ["摘要", "影响范围", "时间线", "根因假设", "处置建议"],
    }


@app.post("/internal/ai/knowledge/search")
def knowledge_search(req: DiagnoseRequest) -> dict[str, Any]:
    return {
        "query": req.alert.title,
        "items": [],
    }


def build_prompt(req: DiagnoseRequest) -> str:
    return "\n".join(
        [
            "你是一个严谨的 AIOps 运维诊断助手。",
            "只允许基于输入里的告警、资产上下文、证据链、聚合信号给出诊断建议。",
            "不要输出 <think>、推理过程、Markdown 大段报告或 JSON 代码块。",
            "如果上下文没有真实证据，必须明确写“待验证”，不要编造变更、SOP、链路或指标。",
            "",
            f"告警级别: {req.alert.level}",
            f"告警标题: {req.alert.title}",
            f"告警来源: {req.alert.source}",
            f"关联应用: {req.alert.app or 'unknown'}",
            f"负责人: {req.alert.owner or 'unknown'}",
            f"原始事件: {req.alert.raw or ''}",
            f"上下文: {req.context}",
            "",
            "请用简短中文输出四段：",
            "1. 初步判断：一句话说明诊断对象和最可能方向。",
            "2. 证据链：只列输入中明确存在的证据。",
            "3. 下一步动作：列 3 条可执行检查项。",
            "4. 置信度：用 high/medium/low，并说明证据缺口。",
        ]
    )


def call_vllm(prompt: str) -> str:
    if AI_MOCK_MODE:
        return ""

    client = OpenAI(base_url=VLLM_BASE_URL, api_key=VLLM_API_KEY)
    completion = client.chat.completions.create(
        model=VLLM_MODEL,
        messages=[
            {"role": "system", "content": "你是一个严谨的 AIOps 运维诊断助手。"},
            {"role": "user", "content": prompt},
        ],
        temperature=AI_TEMPERATURE,
        max_tokens=AI_MAX_TOKENS,
    )
    return completion.choices[0].message.content or ""


def to_structured_response(req: DiagnoseRequest, llm_text: str) -> DiagnosisResponse:
    context = req.context or {}
    summary = strip_think(llm_text).strip()
    if not summary:
        summary = fallback_summary(req)

    return DiagnosisResponse(
        model=VLLM_MODEL,
        streaming=True,
        steps=[
            DiagnosisStep(
                kind="cause",
                title="初步判断",
                content=summary,
                active=True,
            ),
            DiagnosisStep(
                kind="impact",
                title="影响范围",
                content=context_text(context, ["impact", "affectedApps", "apps", "scope"], "待验证：当前上下文没有明确影响范围。"),
            ),
            DiagnosisStep(
                kind="action",
                title="建议动作",
                content=action_text(context),
            ),
        ],
        relatedChanges=context_list(context, ["relatedChanges", "changes", "recentChanges"]),
        relatedSops=context_list(context, ["relatedSops", "sops"]),
        suggestedOwner=req.alert.owner or "SRE",
        confidence=confidence_text(context),
        contextSnapshot={
            "alert": req.alert.title,
            "app": req.alert.app,
            "assetId": req.alert.asset_id,
            "source": req.alert.source,
            "inputContext": req.context,
        },
        generatedReport=summary,
    )


def strip_think(text: str) -> str:
    if not text:
        return ""
    while True:
        start = text.lower().find("<think>")
        end = text.lower().find("</think>")
        if start == -1 or end == -1 or end < start:
            return text.strip()
        text = text[:start] + text[end + len("</think>") :]


def fallback_summary(req: DiagnoseRequest) -> str:
    target = req.alert.app or req.alert.asset_id or req.alert.title
    return (
        f"初步判断：{target} 触发 {req.alert.level} 级诊断任务，但当前只有任务字段，缺少真实指标、日志或变更证据。\n"
        "证据链：仅收到告警标题、来源、资产信息和上下文快照。\n"
        "下一步动作：补充监控曲线；补充日志/慢查询；补充最近变更记录。\n"
        "置信度：low，证据不足。"
    )


def context_text(context: dict[str, Any], keys: list[str], fallback: str) -> str:
    for key in keys:
        value = context.get(key)
        if isinstance(value, list) and value:
            return "、".join(short_value(item) for item in value if short_value(item))
        text = short_value(value)
        if text:
            return text
    return fallback


def context_list(context: dict[str, Any], keys: list[str]) -> list[str]:
    for key in keys:
        value = context.get(key)
        if isinstance(value, list):
            return [short_value(item) for item in value if short_value(item)]
        text = short_value(value)
        if text:
            return [text]
    return []


def short_value(value: Any) -> str:
    if value is None:
        return ""
    if isinstance(value, (str, int, float, bool)):
        return str(value).strip()
    if isinstance(value, dict):
        for key in ("title", "name", "assetName", "metricName", "kind", "description"):
            text = short_value(value.get(key))
            if text:
                return text
    return ""


def action_text(context: dict[str, Any]) -> str:
    source = short_value(context.get("source"))
    signal_count = short_value(context.get("signalCount"))
    if source == "aliyun_context" or signal_count:
        return "核对聚合信号仍是否持续；查看关联云资源监控曲线；补充日志、慢查询或发布记录后再复判。"
    return "先补充真实指标曲线、日志或变更证据；再执行根因排序；证据不足时不要直接回滚。"


def confidence_text(context: dict[str, Any]) -> str:
    signal_count = context.get("signalCount")
    event_count = context.get("eventCount")
    if isinstance(event_count, (int, float)) and event_count > 0:
        return "medium"
    if isinstance(signal_count, (int, float)) and signal_count > 0:
        return "medium"
    return "low"


if __name__ == "__main__":
    import uvicorn

    host = get_env("AI_SERVER_HOST", get(CONFIG, "server.host", "0.0.0.0"))
    port = get_int_env("AI_SERVER_PORT", int(get(CONFIG, "server.port", 8090)))
    uvicorn.run(app, host=host, port=port, reload=False)
