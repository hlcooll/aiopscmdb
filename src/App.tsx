import { useCallback, useEffect, useState } from "react";
import {
  Activity,
  AlertTriangle,
  ArrowUpRight,
  Bot,
  Boxes,
  BrainCircuit,
  Check,
  CheckCircle2,
  ChevronDown,
  CircleDot,
  ClipboardList,
  Clock3,
  CloudCog,
  Database,
  FileText,
  Gauge,
  GitBranch,
  HardDrive,
  Layers3,
  Network,
  Pencil,
  RadioTower,
  RefreshCw,
  SendHorizontal,
  Server,
  Settings,
  ShieldCheck,
  Sparkles,
  TerminalSquare,
  Trash2,
  UploadCloud,
  X,
  Zap
} from "lucide-react";

type KPI = {
  label: string;
  value: string;
  meta: string;
  tone: string;
  delta: string;
};

type ModelStatus = {
  provider: string;
  name: string;
  model: string;
  baseUrl: string;
  apiKey?: string;
  online: boolean;
  firstTokenMs: number;
  statusText: string;
  streamEnabled: boolean;
  timeoutSeconds: number;
};

type AlertItem = {
  id: string;
  level: string;
  title: string;
  source: string;
  app: string;
  owner: string;
  time: string;
  status: string;
  assetId: string;
  rawEvent: string;
};

type GraphNode = {
  id: string;
  label: string;
  x: number;
  y: number;
  type: string;
  hot?: boolean;
  alert?: boolean;
};

type GraphEdge = {
  source: string;
  target: string;
  alert?: boolean;
};

type DiagnosisStep = {
  kind: string;
  title: string;
  content: string;
  active?: boolean;
};

type DiagnosisSummary = {
  model: string;
  streaming: boolean;
  steps: DiagnosisStep[];
  relatedChanges: string[];
  relatedSops: string[];
  suggestedOwner: string;
  confidence: string;
  contextSnapshot: Record<string, unknown>;
  generatedReport?: string;
};

type OpsSignal = {
  title: string;
  value: string;
  icon: string;
};

type AssetImportSource = {
  id: string;
  name: string;
  kind: string;
  status: string;
  lastSync: string;
  assetCount: number;
  description: string;
};

type AssetImportJob = {
  id: string;
  source: string;
  fileName: string;
  status: string;
  total: number;
  created: number;
  updated: number;
  failed: number;
  started: string;
};

type AssetImportQuality = {
  label: string;
  value: string;
  tone: string;
};

type AssetImportCenter = {
  sources: AssetImportSource[];
  jobs: AssetImportJob[];
  quality: AssetImportQuality[];
};

type AssetImportUploadResult = {
  job: AssetImportJob;
  center: AssetImportCenter;
  graph: DashboardData["graph"];
};

type AssetInventoryItem = {
  id: string;
  folderId: string;
  name: string;
  provider: string;
  type: string;
  region: string;
  environment: string;
  ip: string;
  owner: string;
  status: string;
};

type AssetFolder = {
  id: string;
  parentId?: string;
  name: string;
  folderType: string;
  provider?: string;
  sortOrder: number;
};

type AssetProviderGroup = {
  provider: string;
  displayName: string;
  total: number;
  healthy: number;
  warning: number;
  items: AssetInventoryItem[];
};

type AssetInventory = {
  total: number;
  folders: AssetFolder[];
  groups: AssetProviderGroup[];
};

type CloudAccount = {
  id: string;
  folderId: string;
  provider: string;
  name: string;
  accessKeyId: string;
  secretMasked: string;
  defaultRegion: string;
  status: string;
  lastSyncAt?: string;
  lastSyncSummary?: string;
};

type LocalAssetPayload = {
  name: string;
  type: string;
  ip: string;
  region: string;
  environment: string;
  owner: string;
  status: string;
};

type LocalAssetResult = {
  item?: AssetInventoryItem;
  items?: AssetInventoryItem[];
  inventory: AssetInventory;
  created: number;
  updated: number;
  message: string;
};

type DetailPanel = {
  title: string;
  eyebrow: string;
  body: string;
  items?: string[];
};

type ChatMessage = {
  role: "user" | "assistant";
  content: string;
};

type MiddlewareCheck = {
  name: string;
  target: string;
  online: boolean;
  latencyMs: number;
  message: string;
};

type DiagnosisTask = {
  id: string;
  source: string;
  title: string;
  severity: string;
  status: string;
  priority: string;
  assetId: string;
  assetName: string;
  alertContent: string;
  rawEvent: string;
  contextSnapshot: Record<string, unknown>;
  report?: DiagnosisSummary;
  errorMessage?: string;
  createdAt: string;
  startedAt?: string;
  finishedAt?: string;
};

type DiagnosisTaskPayload = {
  title: string;
  source: string;
  severity: string;
  priority: string;
  assetId: string;
  assetName: string;
  alertContent: string;
  rawEvent: string;
  context: Record<string, unknown>;
};

type DashboardData = {
  overview: {
    environment: string;
    timeRange: string;
    kpis: KPI[];
    model: ModelStatus;
  };
  graph: {
    nodes: GraphNode[];
    edges: GraphEdge[];
  };
  alerts: AlertItem[];
  diagnosis: DiagnosisSummary;
  signals: OpsSignal[];
};

const navItems = [
  { label: "总览", icon: Gauge },
  { label: "诊断任务", icon: ClipboardList },
  { label: "资产", icon: Boxes },
  { label: "模型设置", icon: Settings }
];

const fallbackDashboard: DashboardData = {
  overview: {
    environment: "生产环境",
    timeRange: "近 24 小时",
    kpis: [
      { label: "资产服务器", value: "0", meta: "等待后端资产数据", tone: "good", delta: "" },
      { label: "云账号", value: "0", meta: "等待后端账号数据", tone: "ai", delta: "" },
      { label: "需关注资产", value: "0", meta: "等待后端同步", tone: "warn", delta: "" },
      { label: "诊断任务", value: "0", meta: "无已完成任务", tone: "ai", delta: "" }
    ],
    model: {
      provider: "vllm",
      name: "local-qwq-32b",
      model: "qwq-32b",
      baseUrl: "http://localhost:8000/v1",
      online: false,
      firstTokenMs: 0,
      statusText: "后端未连接 · 使用本地兜底数据",
      streamEnabled: true,
      timeoutSeconds: 120
    }
  },
  graph: {
    nodes: [
      { id: "root", label: "等待资产同步", x: 50, y: 42, type: "entry" }
    ],
    edges: []
  },
  alerts: [],
  diagnosis: {
    model: "qwq-32b",
    streaming: true,
    steps: [
      { kind: "cause", title: "等待诊断任务", content: "当前没有已完成的真实诊断任务。", active: true },
      { kind: "impact", title: "影响范围", content: "待真实任务提供影响对象。" },
      { kind: "action", title: "下一步动作", content: "从资产页同步云资产与监控信号，再进入诊断任务开始分析。" }
    ],
    relatedChanges: [],
    relatedSops: [],
    suggestedOwner: "待分派",
    confidence: "low",
    contextSnapshot: {}
  },
  signals: [
    { title: "云账号", value: "等待后端数据", icon: "asset" },
    { title: "资产快照", value: "等待同步", icon: "asset" },
    { title: "需关注资产", value: "等待聚合", icon: "change" },
    { title: "诊断任务", value: "无已完成任务", icon: "closure" }
  ]
};

const fallbackImportCenter: AssetImportCenter = {
  sources: [
    {
      id: "csv",
      name: "CSV / Excel 批量导入",
      kind: "file",
      status: "ready",
      lastSync: "待上传",
      assetCount: 0,
      description: "适合主机、数据库、应用台账一次性导入。"
    },
    {
      id: "cloud",
      name: "云厂商资源同步",
      kind: "cloud",
      status: "configured",
      lastSync: "12 分钟前",
      assetCount: 486,
      description: "同步 ECS、RDS、SLB、VPC 与安全组关系。"
    },
    {
      id: "prometheus",
      name: "Prometheus 发现",
      kind: "metrics",
      status: "connected",
      lastSync: "3 分钟前",
      assetCount: 214,
      description: "从 targets、labels 和服务发现中识别运行中资产。"
    },
    {
      id: "ansible",
      name: "Ansible Inventory",
      kind: "inventory",
      status: "pending",
      lastSync: "未配置",
      assetCount: 0,
      description: "后续用于主机分组、SSH 元数据和运维标签同步。"
    }
  ],
  jobs: [
    { id: "job-20260622-001", source: "云厂商资源同步", fileName: "aliyun-prod", status: "succeeded", total: 486, created: 28, updated: 458, failed: 0, started: "12 分钟前" },
    { id: "job-20260622-002", source: "Prometheus 发现", fileName: "prod-targets", status: "running", total: 214, created: 9, updated: 183, failed: 0, started: "3 分钟前" },
    { id: "job-20260621-019", source: "CSV / Excel 批量导入", fileName: "database-assets.xlsx", status: "warning", total: 73, created: 11, updated: 57, failed: 5, started: "昨天 18:40" }
  ],
  quality: [
    { label: "字段完整率", value: "94.2%", tone: "good" },
    { label: "关系识别率", value: "81.7%", tone: "ai" },
    { label: "重复资产", value: "12", tone: "warn" },
    { label: "待人工确认", value: "5", tone: "danger" }
  ]
};

const fallbackAssets: AssetInventory = {
  total: 0,
  folders: [
    { id: "root", name: "资产", folderType: "root", sortOrder: 0 },
    { id: "cloud", parentId: "root", name: "云", folderType: "cloud", sortOrder: 10 },
    { id: "aliyun", parentId: "cloud", name: "阿里云", folderType: "provider", provider: "aliyun", sortOrder: 11 },
    { id: "local", parentId: "root", name: "本地", folderType: "local", provider: "local", sortOrder: 20 }
  ],
  groups: [
    {
      provider: "aliyun",
      displayName: "阿里云",
      total: 0,
      healthy: 0,
      warning: 0,
      items: []
    },
    {
      provider: "local",
      displayName: "本地",
      total: 0,
      healthy: 0,
      warning: 0,
      items: []
    }
  ]
};

function nodeClass(type: string) {
  return `graph-node graph-node-${type}`;
}

function signalIcon(icon: string) {
  const icons = {
    knowledge: ShieldCheck,
    change: Clock3,
    asset: Server,
    closure: CheckCircle2
  };
  return icons[icon as keyof typeof icons] ?? ShieldCheck;
}

function sourceIcon(kind: string) {
  const icons = {
    file: FileText,
    cloud: CloudCog,
    metrics: RadioTower,
    inventory: Boxes
  };
  return icons[kind as keyof typeof icons] ?? Database;
}

export function App() {
  const [dashboard, setDashboard] = useState<DashboardData>(fallbackDashboard);
  const [assets, setAssets] = useState<AssetInventory>(fallbackAssets);
  const [activePage, setActivePage] = useState("总览");
  const [detailPanel, setDetailPanel] = useState<DetailPanel | null>(null);
  const [modelTesting, setModelTesting] = useState(false);
  const [modelSaving, setModelSaving] = useState(false);
  const [modelTestMessage, setModelTestMessage] = useState("");
  const [middlewareTesting, setMiddlewareTesting] = useState(false);
  const [middlewareChecks, setMiddlewareChecks] = useState<MiddlewareCheck[]>([]);
  const [apiStatus, setApiStatus] = useState<"loading" | "live" | "fallback">("loading");
  const [diagnosing, setDiagnosing] = useState(false);
  const [chatMessages, setChatMessages] = useState<ChatMessage[]>([]);
  const [chatInput, setChatInput] = useState("");
  const [chatSending, setChatSending] = useState(false);
  const [chatError, setChatError] = useState("");
  const [cloudAccounts, setCloudAccounts] = useState<CloudAccount[]>([]);
  const [diagnosisTasks, setDiagnosisTasks] = useState<DiagnosisTask[]>([]);
  const [selectedTaskId, setSelectedTaskId] = useState("");
  const [diagnosisBatchMessage, setDiagnosisBatchMessage] = useState("");

  const loadDashboard = useCallback(async () => {
    setApiStatus("loading");
    try {
      const response = await fetch("/api/dashboard");
      if (!response.ok) {
        throw new Error(`dashboard api ${response.status}`);
      }
      const data = (await response.json()) as DashboardData;
      setDashboard(data);
      setApiStatus("live");
    } catch (error) {
      console.warn("dashboard api unavailable, using fallback data", error);
      setDashboard(fallbackDashboard);
      setApiStatus("fallback");
    }
  }, []);

  const loadAssets = useCallback(async () => {
    try {
      const response = await fetch("/api/assets");
      if (!response.ok) {
        throw new Error(`assets api ${response.status}`);
      }
      const data = (await response.json()) as AssetInventory;
      setAssets(data);
      setApiStatus("live");
    } catch (error) {
      console.warn("assets api unavailable, using fallback data", error);
      setAssets(fallbackAssets);
      setApiStatus("fallback");
    }
  }, []);

  const loadAliyunAccounts = useCallback(async () => {
    try {
      const response = await fetch("/api/cloud/aliyun/accounts");
      if (!response.ok) {
        throw new Error(`aliyun accounts api ${response.status}`);
      }
      const data = (await response.json()) as { items: CloudAccount[] };
      setCloudAccounts(data.items);
    } catch (error) {
      console.warn("aliyun accounts api unavailable", error);
      setCloudAccounts([]);
    }
  }, []);

  const loadDiagnosisTasks = useCallback(async () => {
    try {
      const response = await fetch("/api/diagnosis/tasks");
      if (!response.ok) {
        throw new Error(`diagnosis tasks api ${response.status}`);
      }
      const data = (await response.json()) as { items: DiagnosisTask[] };
      setDiagnosisTasks(data.items);
      setSelectedTaskId((current) => current || data.items[0]?.id || "");
      setApiStatus("live");
    } catch (error) {
      console.warn("diagnosis tasks api unavailable", error);
      setDiagnosisTasks([]);
      setApiStatus("fallback");
    }
  }, []);

  useEffect(() => {
    void loadDashboard();
    void loadAssets();
    void loadAliyunAccounts();
    void loadDiagnosisTasks();
  }, [loadDashboard, loadAssets, loadAliyunAccounts, loadDiagnosisTasks]);

  const startDashboardDiagnosis = async () => {
    const alerts = dashboard.alerts;
    if (alerts.length === 0) return;
    const scannedAssets = inventoryItems(assets);
    const scannedServerCount = scannedAssets.filter((asset) => isServerAssetType(asset.type)).length;
    const alertAssetNames = alerts.map((alert) => alertAssetLabel(alert));
    const scanScopeText = `扫描范围：已同步资产 ${scannedAssets.length} 条，服务器资产 ${scannedServerCount} 台/实例；触发诊断资产 ${alerts.length} 个。`;

    setDiagnosing(true);
    setDiagnosisBatchMessage(`${scanScopeText}\n触发诊断资产：${alertAssetNames.join("、")}\n正在创建诊断任务...`);
    try {
      const createdOrExisting: DiagnosisTask[] = [];
      const createdAssets: string[] = [];
      const reusedAssets: string[] = [];
      const queuedAssets: string[] = [];
      let createdCount = 0;
      let reusedCount = 0;
      let queuedCount = 0;
      let knownTasks = diagnosisTasks;
      for (const alert of alerts) {
        const existing = knownTasks.find((task) => (
          task.assetId === alert.assetId &&
          task.rawEvent === alert.rawEvent &&
          task.title === alert.title
        ));
        const task = existing ?? (await createDiagnosisTask(diagnosisTaskPayloadFromAlert(alert))).task;
        if (existing) {
          reusedCount += 1;
          reusedAssets.push(alertAssetLabel(alert));
        } else {
          createdCount += 1;
          createdAssets.push(alertAssetLabel(alert));
          knownTasks = [task, ...knownTasks];
        }
        createdOrExisting.push(task);
        if (!["queued", "running", "completed"].includes(task.status)) {
          await startDiagnosisTask(task.id);
          queuedCount += 1;
          queuedAssets.push(alertAssetLabel(alert));
        }
      }
      await loadDiagnosisTasks();
      setSelectedTaskId(createdOrExisting[0]?.id ?? "");
      setDiagnosisBatchMessage([
        scanScopeText,
        `触发诊断资产：${alertAssetNames.join("、")}`,
        `诊断任务：新建 ${createdCount} 个，复用 ${reusedCount} 个，入队 ${queuedCount} 个。`,
        createdAssets.length ? `新建任务：${createdAssets.join("、")}` : "",
        reusedAssets.length ? `复用任务：${reusedAssets.join("、")}` : "",
        queuedAssets.length ? `本次入队：${queuedAssets.join("、")}` : "本次入队：无，已有任务已在队列中或已完成。"
      ].filter(Boolean).join("\n"));
      setActivePage("诊断任务");
      setApiStatus("live");
    } catch (error) {
      console.warn("start diagnosis unavailable", error);
      setDiagnosisBatchMessage(error instanceof Error ? error.message : "批量开始诊断失败");
      setApiStatus("fallback");
    } finally {
      setDiagnosing(false);
    }
  };

  const refreshActivePage = () => {
    if (activePage === "资产") {
      void loadAssets();
      void loadAliyunAccounts();
      return;
    }
    if (activePage === "诊断任务") {
      void loadDiagnosisTasks();
      return;
    }
    void loadDashboard();
  };

  const generateReport = () => {
    setDetailPanel({
      eyebrow: "Incident Report",
      title: "故障报告草稿",
      body: diagnosis.generatedReport || "当前没有已完成的真实诊断报告。请先从真实资产或聚合信号创建诊断任务。",
      items: [
        `模型：${diagnosis.model}`,
        `建议负责人：${diagnosis.suggestedOwner}`,
        `置信度：${diagnosis.confidence}`,
        `相关变更：${diagnosis.relatedChanges.join("、")}`,
        `相关 SOP：${diagnosis.relatedSops.join("、")}`
      ]
    });
  };

  const testModelConnection = async () => {
    setModelTesting(true);
    setModelTestMessage("");
    try {
      const response = await fetch("/api/model-settings/test", { method: "POST" });
      if (!response.ok) throw new Error(await apiErrorMessage(response, "模型连接测试失败"));
      const result = (await response.json()) as { online: boolean; status: string; provider: string };
      setModelTestMessage(`${result.provider}：${result.online ? "在线" : result.status}`);
      setApiStatus("live");
    } catch (error) {
      setModelTestMessage(error instanceof Error ? error.message : "模型连接测试失败");
      setApiStatus("fallback");
    } finally {
      setModelTesting(false);
    }
  };

  const saveModelSettings = async (values: ModelStatus) => {
    setModelSaving(true);
    setModelTestMessage("");
    try {
      const response = await fetch("/api/model-settings/default", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          provider: values.provider,
          name: values.name,
          model: values.model,
          baseUrl: values.baseUrl,
          apiKey: values.apiKey ?? "",
          streamEnabled: values.streamEnabled,
          timeoutSeconds: values.timeoutSeconds
        })
      });
      if (!response.ok) throw new Error(await apiErrorMessage(response, "保存模型配置失败"));
      const saved = (await response.json()) as ModelStatus;
      setDashboard((current) => ({
        ...current,
        overview: { ...current.overview, model: saved },
        diagnosis: { ...current.diagnosis, model: saved.model }
      }));
      setModelTestMessage("模型配置已保存到 PostgreSQL");
      setApiStatus("live");
    } catch (error) {
      setModelTestMessage(error instanceof Error ? error.message : "保存模型配置失败");
      setApiStatus("fallback");
    } finally {
      setModelSaving(false);
    }
  };

  const testMiddlewareConnection = async () => {
    setMiddlewareTesting(true);
    try {
      const response = await fetch("/api/middleware/test", { method: "POST" });
      if (!response.ok) throw new Error(await apiErrorMessage(response, "中间件连接测试失败"));
      const result = (await response.json()) as { items: MiddlewareCheck[] };
      setMiddlewareChecks(result.items);
      setApiStatus("live");
    } catch (error) {
      setMiddlewareChecks([
        {
          name: "Middleware",
          target: "config",
          online: false,
          latencyMs: 0,
          message: error instanceof Error ? error.message : "中间件连接测试失败"
        }
      ]);
      setApiStatus("fallback");
    } finally {
      setMiddlewareTesting(false);
    }
  };

  const createAssetFolder = async (parentId: string, name: string) => {
    const response = await fetch("/api/assets/folders", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ parentId, name, folderType: "custom" })
    });
    if (!response.ok) {
      throw new Error(await apiErrorMessage(response, "添加子目录失败"));
    }
    const data = (await response.json()) as AssetInventory;
    setAssets(data);
  };

  const saveAliyunFromCSV = async () => {
    const response = await fetch("/api/cloud/aliyun/accounts/from-csv", { method: "POST" });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "读取 AccessKey.csv 失败"));
    const result = (await response.json()) as { account: CloudAccount; accounts?: CloudAccount[]; message: string };
    setCloudAccounts(result.accounts ?? [result.account]);
    await loadAssets();
    return result;
  };

  const saveAliyunAccount = async (payload: { name: string; accessKeyId: string; accessKeySecret: string; defaultRegion: string }) => {
    const response = await fetch("/api/cloud/aliyun/accounts", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "保存阿里云账号失败"));
    const result = (await response.json()) as { account: CloudAccount; accounts?: CloudAccount[]; message: string };
    setCloudAccounts(result.accounts ?? [result.account]);
    await loadAssets();
    return result;
  };

  const testAliyunAccount = async (accountId: string) => {
    const response = await fetch(`/api/cloud/aliyun/accounts/${encodeURIComponent(accountId)}/test`, { method: "POST" });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "测试阿里云账号失败"));
    const result = (await response.json()) as { account: CloudAccount; message: string };
    setCloudAccounts((current) => updateCloudAccount(current, result.account));
    return result;
  };

  const syncAliyunAssets = async (accountId: string) => {
    const response = await fetch(`/api/cloud/aliyun/accounts/${encodeURIComponent(accountId)}/sync`, { method: "POST" });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "同步阿里云资产失败"));
    const result = (await response.json()) as { account: CloudAccount; accounts?: CloudAccount[]; inventory: AssetInventory; message: string };
    setAssets(result.inventory);
    setCloudAccounts(result.accounts ?? updateCloudAccount(cloudAccounts, result.account));
    return result;
  };

  const renameAliyunAccount = async (accountId: string, name: string) => {
    const response = await fetch(`/api/cloud/aliyun/accounts/${encodeURIComponent(accountId)}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name })
    });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "修改阿里云账号名称失败"));
    const result = (await response.json()) as { account: CloudAccount; accounts?: CloudAccount[]; message: string };
    setCloudAccounts(result.accounts ?? updateCloudAccount(cloudAccounts, result.account));
    await loadAssets();
    return result;
  };

  const importLocalAssetsFromCSV = async () => {
    const response = await fetch("/api/local/assets/from-csv", { method: "POST" });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "导入 local-assets.csv 失败"));
    const result = (await response.json()) as LocalAssetResult;
    setAssets(result.inventory);
    return result;
  };

  const saveLocalAsset = async (payload: LocalAssetPayload) => {
    const response = await fetch("/api/local/assets", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "保存本地资产失败"));
    const result = (await response.json()) as LocalAssetResult;
    setAssets(result.inventory);
    return result;
  };

  const discoverLocalAssets = async () => {
    const response = await fetch("/api/local/assets/discover", { method: "POST" });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "自动发现本地资产失败"));
    const result = (await response.json()) as LocalAssetResult;
    setAssets(result.inventory);
    return result;
  };

  const deleteLocalAsset = async (assetId: string) => {
    const response = await fetch(`/api/local/assets/${encodeURIComponent(assetId)}`, { method: "DELETE" });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "删除本地资产失败"));
    const result = (await response.json()) as LocalAssetResult;
    setAssets(result.inventory);
    return result;
  };

  const createDiagnosisTask = async (payload: DiagnosisTaskPayload) => {
    const response = await fetch("/api/diagnosis/tasks", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "创建诊断任务失败"));
    const result = (await response.json()) as { task: DiagnosisTask; message: string };
    setDiagnosisTasks((current) => [result.task, ...current.filter((task) => task.id !== result.task.id)]);
    setSelectedTaskId(result.task.id);
    return result;
  };

  const startDiagnosisTask = async (taskId: string) => {
    const response = await fetch(`/api/diagnosis/tasks/${encodeURIComponent(taskId)}/start`, { method: "POST" });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "开始诊断失败"));
    const result = (await response.json()) as { task: DiagnosisTask; message: string };
    setDiagnosisTasks((current) => updateDiagnosisTask(current, result.task));
    window.setTimeout(() => void loadDiagnosisTasks(), 1200);
    return result;
  };

  const sendTaskMessage = async (taskId: string, messages: ChatMessage[]) => {
    const response = await fetch(`/api/diagnosis/tasks/${encodeURIComponent(taskId)}/messages`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ messages, context: {} })
    });
    if (!response.ok) throw new Error(await apiErrorMessage(response, "任务追问失败"));
    return (await response.json()) as { message: string; model: string };
  };

  const sendChatMessage = async () => {
    const content = chatInput.trim();
    if (!content || chatSending) return;

    const nextMessages: ChatMessage[] = [...chatMessages, { role: "user", content }];
    setChatMessages(nextMessages);
    setChatInput("");
    setChatError("");
    setChatSending(true);
    try {
      const response = await fetch("/api/ai/chat", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          messages: nextMessages,
          context: {
            diagnosis: diagnosis.contextSnapshot,
            steps: diagnosis.steps,
            relatedChanges: diagnosis.relatedChanges,
            relatedSops: diagnosis.relatedSops
          }
        })
      });
      if (!response.ok) throw new Error(await apiErrorMessage(response, "模型对话失败"));
      const result = (await response.json()) as { message: string; model: string };
      setChatMessages((current) => [...current, { role: "assistant", content: result.message }]);
      setApiStatus("live");
    } catch (error) {
      setChatError(error instanceof Error ? error.message : "模型对话失败");
      setApiStatus("fallback");
    } finally {
      setChatSending(false);
    }
  };

  const { overview, diagnosis } = dashboard;
  const isOverviewPage = activePage === "总览";
  const pageTitle = activePage === "模型设置" ? "模型设置" : activePage === "资产" ? "资产" : activePage === "诊断任务" ? "诊断任务" : "AIOps 运维态势总览";

  return (
    <div className="app-shell">
      <aside className="sidebar" aria-label="主导航">
        <div className="brand">
          <div className="brand-mark">
            <CloudCog size={24} aria-hidden="true" />
          </div>
          <div>
            <strong>AIOps CMDB</strong>
            <span>OpsGraph Console</span>
          </div>
        </div>

        <nav className="nav-list">
          {navItems.map((item) => (
            <button
              className={`nav-item ${activePage === item.label ? "is-active" : ""}`}
              key={item.label}
              aria-current={activePage === item.label ? "page" : undefined}
              onClick={() => setActivePage(item.label)}
            >
              <item.icon size={18} aria-hidden="true" />
              <span>{item.label}</span>
            </button>
          ))}
        </nav>

        <div className="model-card">
          <div className="model-card-head">
            <Bot size={18} aria-hidden="true" />
            <span>本地模型</span>
          </div>
          <strong>{overview.model.model} / {overview.model.provider}</strong>
          <p>{overview.model.baseUrl}</p>
          <div className="model-pulse">
            <span />
            {overview.model.statusText}
          </div>
        </div>
      </aside>

      <main className="main-panel">
        <header className="topbar">
          <div>
            <p className="eyebrow">{overview.environment} · {overview.timeRange}</p>
            <h1>{pageTitle}</h1>
          </div>
          <div className="topbar-actions">
            <button
              className="icon-button"
              aria-label="刷新数据"
              title="刷新数据"
              onClick={refreshActivePage}
            >
              <RefreshCw size={18} aria-hidden="true" />
            </button>
            {isOverviewPage ? (
              <button className="primary-button" onClick={startDashboardDiagnosis} disabled={diagnosing || dashboard.alerts.length === 0}>
                <Sparkles size={18} aria-hidden="true" />
                {diagnosing ? "诊断中" : dashboard.alerts.length === 0 ? "无异常信号" : `开始诊断 ${dashboard.alerts.length} 个资产`}
              </button>
            ) : null}
          </div>
        </header>

        {activePage === "模型设置" ? (
          <ModelSettingsPage
            model={overview.model}
            testing={modelTesting}
            message={modelTestMessage}
            onTest={testModelConnection}
            saving={modelSaving}
            onSave={saveModelSettings}
            middlewareTesting={middlewareTesting}
            middlewareChecks={middlewareChecks}
            onMiddlewareTest={testMiddlewareConnection}
          />
        ) : activePage === "资产" ? (
          <AssetsPage
            assets={assets}
            aliyunAccounts={cloudAccounts}
            onCreateFolder={createAssetFolder}
            onSaveAliyunFromCSV={saveAliyunFromCSV}
            onSaveAliyunAccount={saveAliyunAccount}
            onTestAliyunAccount={testAliyunAccount}
            onSyncAliyunAssets={syncAliyunAssets}
            onRenameAliyunAccount={renameAliyunAccount}
            onImportLocalAssetsFromCSV={importLocalAssetsFromCSV}
            onSaveLocalAsset={saveLocalAsset}
            onDiscoverLocalAssets={discoverLocalAssets}
            onDeleteLocalAsset={deleteLocalAsset}
          />
        ) : activePage === "诊断任务" ? (
          <DiagnosisTasksPage
            tasks={diagnosisTasks}
            selectedTaskId={selectedTaskId}
            modelName={overview.model.model}
            onSelectTask={setSelectedTaskId}
            onCreateTask={createDiagnosisTask}
            onStartTask={startDiagnosisTask}
            onSendTaskMessage={sendTaskMessage}
            onRefresh={loadDiagnosisTasks}
            batchMessage={diagnosisBatchMessage}
          />
        ) : (
          <>
        <section className="ai-only-grid">
          <article className="panel ai-panel ai-diagnosis-panel">
            <div className="section-head">
              <div>
                <p className="eyebrow">QwQ-32B Reasoning</p>
                <h2>AI 诊断摘要</h2>
              </div>
              <span className={`status-chip ${apiStatus === "live" ? "good" : "warn"}`}>
                <CircleDot size={14} aria-hidden="true" />
                {apiStatus === "live" ? "api live" : apiStatus === "loading" ? "loading" : "fallback"}
              </span>
            </div>
            <div className="diagnosis-box">
              {diagnosis.steps.map((step) => (
                <div className={`diagnosis-step ${step.active ? "active" : ""}`} key={step.kind}>
                  {step.kind === "impact" ? (
                    <Network size={18} aria-hidden="true" />
                  ) : step.kind === "action" ? (
                    <TerminalSquare size={18} aria-hidden="true" />
                  ) : (
                    <BrainCircuit size={18} aria-hidden="true" />
                  )}
                  <div>
                    <strong>{step.title}</strong>
                    <p>{step.content}</p>
                  </div>
                </div>
              ))}
            </div>
            <button className="secondary-button full-width" onClick={generateReport}>
              生成故障报告
              <ArrowUpRight size={16} aria-hidden="true" />
            </button>
          </article>

          <article className="panel chat-panel">
            <div className="section-head">
              <div>
                <p className="eyebrow">Model Chat</p>
                <h2>和模型对话</h2>
              </div>
              <span className="status-chip good">
                <Bot size={14} aria-hidden="true" />
                {overview.model.model}
              </span>
            </div>
            <div className="chat-thread" aria-label="模型对话记录">
              {chatMessages.length === 0 ? (
                <div className="chat-empty">
                  <Bot size={22} aria-hidden="true" />
                  <p>等待真实模型回复。模型不可用时不会生成替代回答。</p>
                </div>
              ) : (
                chatMessages.map((message, index) => (
                  <div className={`chat-message ${message.role}`} key={`${message.role}-${index}`}>
                    <span>{message.role === "user" ? "你" : overview.model.model}</span>
                    <p>{message.content}</p>
                  </div>
                ))
              )}
            </div>
            {chatError ? <div className="chat-error">{chatError}</div> : null}
            <form
              className="chat-composer"
              onSubmit={(event) => {
                event.preventDefault();
                void sendChatMessage();
              }}
            >
              <textarea
                aria-label="输入要问模型的问题"
                placeholder="继续追问：下一步该查什么？是否需要回滚？"
                value={chatInput}
                onChange={(event) => setChatInput(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" && !event.shiftKey) {
                    event.preventDefault();
                    void sendChatMessage();
                  }
                }}
              />
              <button className="primary-button" type="submit" disabled={chatSending || !chatInput.trim()}>
                <SendHorizontal size={18} aria-hidden="true" />
                {chatSending ? "发送中" : "发送"}
              </button>
            </form>
          </article>
        </section>
          </>
        )}
      </main>
      {detailPanel ? (
        <DetailDrawer detail={detailPanel} onClose={() => setDetailPanel(null)} />
      ) : null}
    </div>
  );
}

async function apiErrorMessage(response: Response, fallback: string) {
  const contentType = response.headers.get("content-type") ?? "";
  if (contentType.includes("application/json")) {
    const data = (await response.json().catch(() => ({}))) as { error?: string };
    if (data.error) return data.error;
  }

  if (response.status === 500) {
    return `${fallback}：后端返回 500，请确认 Go API 已用当前代码重启`;
  }
  if (response.status === 404) {
    return `${fallback}：接口不存在，请重启 Go API`;
  }
  return `${fallback}：HTTP ${response.status}`;
}

function DiagnosisTasksPage({
  tasks,
  selectedTaskId,
  modelName,
  onSelectTask,
  onCreateTask,
  onStartTask,
  onSendTaskMessage,
  onRefresh,
  batchMessage
}: {
  tasks: DiagnosisTask[];
  selectedTaskId: string;
  modelName: string;
  onSelectTask: (taskId: string) => void;
  onCreateTask: (payload: DiagnosisTaskPayload) => Promise<{ task: DiagnosisTask; message: string }>;
  onStartTask: (taskId: string) => Promise<{ task: DiagnosisTask; message: string }>;
  onSendTaskMessage: (taskId: string, messages: ChatMessage[]) => Promise<{ message: string; model: string }>;
  onRefresh: () => Promise<void>;
  batchMessage: string;
}) {
  const selectedTask = tasks.find((task) => task.id === selectedTaskId) ?? tasks[0] ?? null;
  const [creating, setCreating] = useState(false);
  const [startingTaskId, setStartingTaskId] = useState("");
  const [message, setMessage] = useState("");
  const [taskChatMessages, setTaskChatMessages] = useState<ChatMessage[]>([]);
  const [taskChatInput, setTaskChatInput] = useState("");
  const [taskChatSending, setTaskChatSending] = useState(false);
  const [form, setForm] = useState<DiagnosisTaskPayload>({
    title: "",
    source: "manual",
    severity: "P2",
    priority: "P2",
    assetId: "",
    assetName: "",
    alertContent: "",
    rawEvent: "",
    context: {}
  });

  const statusCounts = diagnosisTaskStatusCounts(tasks);
  const reportSteps = selectedTask?.report?.steps?.filter((step) => stripThinkText(step.content).trim()) ?? [];
  const reportText = stripThinkText(selectedTask?.report?.generatedReport ?? "");
  const taskObject = selectedTask ? diagnosisTaskObject(selectedTask) : null;
  const evidenceItems = selectedTask ? diagnosisEvidenceItems(selectedTask) : [];
  const resultCards = selectedTask?.report ? diagnosisResultCards(selectedTask.report, reportSteps, taskObject?.impact ?? "-") : [];

  const submitTask = async () => {
    setCreating(true);
    setMessage("");
    try {
      const result = await onCreateTask(form);
      setMessage(result.message);
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "创建诊断任务失败");
    } finally {
      setCreating(false);
    }
  };

  const startTask = async (taskId: string) => {
    setStartingTaskId(taskId);
    setMessage("");
    try {
      const result = await onStartTask(taskId);
      setMessage(result.message);
      window.setTimeout(() => void onRefresh(), 2200);
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "开始诊断失败");
    } finally {
      setStartingTaskId("");
    }
  };

  const sendTaskChat = async () => {
    if (!selectedTask || !taskChatInput.trim() || taskChatSending) return;
    const nextMessages: ChatMessage[] = [...taskChatMessages, { role: "user", content: taskChatInput.trim() }];
    setTaskChatMessages(nextMessages);
    setTaskChatInput("");
    setTaskChatSending(true);
    setMessage("");
    try {
      const result = await onSendTaskMessage(selectedTask.id, nextMessages);
      setTaskChatMessages((current) => [...current, { role: "assistant", content: result.message }]);
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "任务追问失败");
    } finally {
      setTaskChatSending(false);
    }
  };

  return (
    <section className="diagnosis-workbench">
      <aside className="panel diagnosis-task-list">
        <div className="section-head">
          <div>
            <p className="eyebrow">Redis Stream</p>
            <h2>任务队列</h2>
          </div>
          <span className="status-chip good">{tasks.length}</span>
        </div>

        <div className="diagnosis-status-strip">
          <span>待诊断 <strong>{statusCounts.pending + statusCounts.queued}</strong></span>
          <span>诊断中 <strong>{statusCounts.running}</strong></span>
          <span>已完成 <strong>{statusCounts.completed}</strong></span>
          <span>失败 <strong>{statusCounts.failed}</strong></span>
        </div>

        {batchMessage ? <p className="diagnosis-batch-message">{batchMessage}</p> : null}

        <div className="diagnosis-list-items">
          {tasks.length ? tasks.map((task) => (
            <button
              className={`diagnosis-task-item ${selectedTask?.id === task.id ? "is-active" : ""}`}
              key={task.id}
              onClick={() => {
                onSelectTask(task.id);
                setTaskChatMessages([]);
              }}
            >
              <span className={`task-priority ${task.priority.toLowerCase()}`}>{task.priority}</span>
              <strong>{task.title}</strong>
              <p>{task.assetName || task.assetId || task.source}</p>
              <em>{diagnosisTaskStatusLabel(task.status)}</em>
            </button>
          )) : (
            <div className="asset-empty compact">
              <ClipboardList size={22} aria-hidden="true" />
              <p>暂无诊断任务，可以先新建一条测试告警。</p>
            </div>
          )}
        </div>

        <details className="diagnosis-create-drawer">
          <summary>
            <ClipboardList size={16} aria-hidden="true" />
            调试：手动任务
          </summary>
          <form
            className="diagnosis-create-form"
            onSubmit={(event) => {
              event.preventDefault();
              void submitTask();
            }}
          >
            <label>
              <span>告警标题</span>
              <input value={form.title} onChange={(event) => setForm((current) => ({ ...current, title: event.target.value }))} />
            </label>
            <div className="form-grid-two">
              <label>
                <span>等级</span>
                <select value={form.severity} onChange={(event) => setForm((current) => ({ ...current, severity: event.target.value, priority: event.target.value }))}>
                  <option value="P1">P1</option>
                  <option value="P2">P2</option>
                  <option value="P3">P3</option>
                </select>
              </label>
              <label>
                <span>来源</span>
                <input value={form.source} onChange={(event) => setForm((current) => ({ ...current, source: event.target.value }))} />
              </label>
            </div>
            <label>
              <span>关联资产</span>
              <input value={form.assetName} onChange={(event) => setForm((current) => ({ ...current, assetName: event.target.value }))} />
            </label>
            <label>
              <span>告警内容</span>
              <textarea value={form.alertContent} onChange={(event) => setForm((current) => ({ ...current, alertContent: event.target.value }))} />
            </label>
            <button className="primary-button full-width" type="submit" disabled={creating || !form.title.trim()}>
              <ClipboardList size={18} aria-hidden="true" />
              {creating ? "创建中" : "创建调试任务"}
            </button>
          </form>
        </details>
      </aside>

      <article className="panel diagnosis-task-detail">
        <div className="section-head">
          <div>
            <p className="eyebrow">Diagnosis Task</p>
            <h2>{selectedTask?.title ?? "选择诊断任务"}</h2>
          </div>
          {selectedTask ? <span className={`status-chip ${selectedTask.status === "completed" ? "good" : "warn"}`}>{diagnosisTaskStatusLabel(selectedTask.status)}</span> : null}
        </div>

        {selectedTask ? (
          <>
            <section className="diagnosis-object">
              <div>
                <p className="eyebrow">Diagnose Object</p>
                <h3>{taskObject?.targetName}</h3>
                <p>{taskObject?.summary}</p>
              </div>
              <span className={`task-priority ${selectedTask.priority.toLowerCase()}`}>{selectedTask.priority}</span>
            </section>

            <section className="diagnosis-chain-board">
              <div className="diagnosis-flow" aria-label="诊断链路">
                <div className="flow-node">
                  <RadioTower size={18} aria-hidden="true" />
                  <span>触发信号</span>
                  <strong>{taskObject?.signal}</strong>
                </div>
                <div className="flow-line" />
                <div className="flow-node is-core">
                  <Database size={18} aria-hidden="true" />
                  <span>诊断对象</span>
                  <strong>{taskObject?.targetName}</strong>
                </div>
                <div className="flow-line" />
                <div className="flow-node">
                  <Network size={18} aria-hidden="true" />
                  <span>影响范围</span>
                  <strong>{taskObject?.impact}</strong>
                </div>
                <div className="flow-line" />
                <div className="flow-node">
                  <BrainCircuit size={18} aria-hidden="true" />
                  <span>AI 判断</span>
                  <strong>{selectedTask.report ? "已有结论" : "等待诊断"}</strong>
                </div>
              </div>

              <div className="diagnosis-evidence-list">
                <div className="evidence-head">
                  <strong>证据链</strong>
                  <span>{evidenceItems.length} 条</span>
                </div>
                {evidenceItems.map((item) => (
                  <div className="evidence-item" key={item.label}>
                    <span>{item.label}</span>
                    <p>{item.value}</p>
                  </div>
                ))}
              </div>
            </section>

            {selectedTask.report ? (
              <section className="diagnosis-result-grid">
                {resultCards.map((card, index) => (
                  <div className={`result-card ${index === 0 ? "primary-result" : ""}`} key={card.title}>
                    <span>{card.title}</span>
                    {card.meta ? <strong>{card.meta}</strong> : null}
                    <p>{card.content}</p>
                  </div>
                ))}
              </section>
            ) : (
              <div className="asset-empty compact">
                <BrainCircuit size={22} aria-hidden="true" />
                <p>任务还没有诊断报告，点击开始诊断后会写入 Redis Stream，由 worker 消费生成结果。</p>
              </div>
            )}

            {reportText ? (
              <details className="task-report-drawer">
                <summary>
                  <FileText size={16} aria-hidden="true" />
                  查看原始报告
                </summary>
                <p>{reportText}</p>
              </details>
            ) : null}

            {selectedTask.errorMessage ? <p className="chat-error">{selectedTask.errorMessage}</p> : null}

            <div className="button-row">
              <button className="secondary-button" onClick={() => void onRefresh()}>
                <RefreshCw size={16} aria-hidden="true" />
                刷新任务
              </button>
              <button className="primary-button" onClick={() => void startTask(selectedTask.id)} disabled={!!startingTaskId || selectedTask.status === "running"}>
                <Sparkles size={18} aria-hidden="true" />
                {startingTaskId === selectedTask.id ? "入队中" : "开始诊断"}
              </button>
            </div>

            <section className="task-chat-section">
              <div className="section-head compact-head">
                <div>
                  <p className="eyebrow">Task Chat</p>
                  <h2>任务内追问</h2>
                </div>
                <span className="status-chip good">
                  <Bot size={14} aria-hidden="true" />
                  {modelName}
                </span>
              </div>
              <div className="chat-thread task-chat-thread">
                {taskChatMessages.length ? taskChatMessages.map((item, index) => (
                  <div className={`chat-message ${item.role}`} key={`${item.role}-${index}`}>
                    <span>{item.role === "user" ? "你" : modelName}</span>
                    <p>{stripThinkText(item.content)}</p>
                  </div>
                )) : (
                  <div className="chat-empty">
                    <Bot size={22} aria-hidden="true" />
                    <p>可以基于当前诊断报告继续追问。</p>
                  </div>
                )}
              </div>
              <form
                className="chat-composer task-chat-composer"
                onSubmit={(event) => {
                  event.preventDefault();
                  void sendTaskChat();
                }}
              >
                <textarea
                  value={taskChatInput}
                  onChange={(event) => setTaskChatInput(event.target.value)}
                  placeholder="追问：为什么这么判断？下一步查什么？"
                  disabled={!selectedTask}
                />
                <button className="primary-button" type="submit" disabled={!selectedTask || taskChatSending || !taskChatInput.trim()}>
                  <SendHorizontal size={18} aria-hidden="true" />
                  {taskChatSending ? "发送中" : "发送"}
                </button>
              </form>
            </section>
          </>
        ) : (
          <div className="asset-empty">
            <ClipboardList size={24} aria-hidden="true" />
            <p>还没有任务。</p>
          </div>
        )}
        {message ? <p className="asset-form-message">{message}</p> : null}
      </article>
    </section>
  );
}

function AssetsPage({
  assets,
  aliyunAccounts,
  onCreateFolder,
  onSaveAliyunFromCSV,
  onSaveAliyunAccount,
  onTestAliyunAccount,
  onSyncAliyunAssets,
  onRenameAliyunAccount,
  onImportLocalAssetsFromCSV,
  onSaveLocalAsset,
  onDiscoverLocalAssets,
  onDeleteLocalAsset
}: {
  assets: AssetInventory;
  aliyunAccounts: CloudAccount[];
  onCreateFolder: (parentId: string, name: string) => Promise<void>;
  onSaveAliyunFromCSV: () => Promise<{ account: CloudAccount; accounts?: CloudAccount[]; message: string }>;
  onSaveAliyunAccount: (payload: { name: string; accessKeyId: string; accessKeySecret: string; defaultRegion: string }) => Promise<{ account: CloudAccount; accounts?: CloudAccount[]; message: string }>;
  onTestAliyunAccount: (accountId: string) => Promise<{ account: CloudAccount; message: string }>;
  onSyncAliyunAssets: (accountId: string) => Promise<{ account: CloudAccount; accounts?: CloudAccount[]; inventory: AssetInventory; message: string }>;
  onRenameAliyunAccount: (accountId: string, name: string) => Promise<{ account: CloudAccount; accounts?: CloudAccount[]; message: string }>;
  onImportLocalAssetsFromCSV: () => Promise<LocalAssetResult>;
  onSaveLocalAsset: (payload: LocalAssetPayload) => Promise<LocalAssetResult>;
  onDiscoverLocalAssets: () => Promise<LocalAssetResult>;
  onDeleteLocalAsset: (assetId: string) => Promise<LocalAssetResult>;
}) {
  const [selectedFolderId, setSelectedFolderId] = useState("root");
  const [newFolderName, setNewFolderName] = useState("");
  const [creating, setCreating] = useState(false);
  const [message, setMessage] = useState("");
  const [cloudAccount, setCloudAccount] = useState<CloudAccount | null>(null);
  const [cloudMessage, setCloudMessage] = useState("");
  const [cloudBusy, setCloudBusy] = useState("");
  const [renamingFolderId, setRenamingFolderId] = useState("");
  const [renameValue, setRenameValue] = useState("");
  const [renameBusy, setRenameBusy] = useState(false);
  const [manualAccount, setManualAccount] = useState({
    name: "阿里云生产账号",
    accessKeyId: "",
    accessKeySecret: "",
    defaultRegion: "all-regions"
  });
  const [localBusy, setLocalBusy] = useState("");
  const [localMessage, setLocalMessage] = useState("");
  const [deletingAssetId, setDeletingAssetId] = useState("");
  const [manualLocalAsset, setManualLocalAsset] = useState<LocalAssetPayload>({
    name: "",
    type: "Host",
    ip: "",
    region: "local",
    environment: "prod",
    owner: "",
    status: "healthy"
  });
  const selectedFolder = assets.folders.find((folder) => folder.id === selectedFolderId) ?? assets.folders[0];
  const isAliyunFolder = selectedFolderId === "aliyun" || selectedFolder?.provider === "aliyun";
  const isLocalFolder = selectedFolderId === "local" || selectedFolder?.provider === "local";
  const showLocalDelete = isLocalFolder;
  const selectedCloudAccount = aliyunAccounts.find((account) => account.folderId === selectedFolderId) ?? cloudAccount ?? aliyunAccounts[0] ?? null;
  useEffect(() => {
    if (!assets.folders.some((folder) => folder.id === selectedFolderId)) {
      setSelectedFolderId("root");
    }
  }, [assets.folders, selectedFolderId]);
  const folderIds = descendantFolderIds(assets.folders, selectedFolder?.id ?? "root");
  const visibleAssets = assets.groups.flatMap((group) => group.items ?? []).filter((asset) => folderIds.has(asset.folderId));
  const visibleStats = assetTypeStats(visibleAssets);
  const serverCount = visibleStats.find((item) => item.key === "server")?.count ?? 0;

  const submitFolder = async () => {
    const name = newFolderName.trim();
    if (!name || !selectedFolder) return;
    setCreating(true);
    setMessage("");
    try {
      await onCreateFolder(selectedFolder.id, name);
      setNewFolderName("");
      setMessage("子目录已添加");
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "添加子目录失败");
    } finally {
      setCreating(false);
    }
  };

  const runCloudAction = async (action: string, task: () => Promise<{ account: CloudAccount; message: string }>) => {
    setCloudBusy(action);
    setCloudMessage("");
    try {
      const result = await task();
      setCloudAccount(result.account);
      if (result.account.folderId) {
        setSelectedFolderId(result.account.folderId);
      }
      setCloudMessage(result.message);
    } catch (error) {
      setCloudMessage(error instanceof Error ? error.message : `${action}失败`);
    } finally {
      setCloudBusy("");
    }
  };

  const startRenamingAccount = (folder: AssetFolder) => {
    setRenamingFolderId(folder.id);
    setRenameValue(folder.name);
    setCloudMessage("");
  };

  const cancelRenamingAccount = () => {
    setRenamingFolderId("");
    setRenameValue("");
  };

  const submitAccountRename = async (folder: AssetFolder) => {
    const name = renameValue.trim();
    if (!name) {
      setCloudMessage("账号名称不能为空");
      return;
    }
    setRenameBusy(true);
    setCloudMessage("");
    try {
      const result = await onRenameAliyunAccount(folder.id, name);
      setCloudAccount(result.account);
      setSelectedFolderId(result.account.folderId);
      setCloudMessage(result.message);
      cancelRenamingAccount();
    } catch (error) {
      setCloudMessage(error instanceof Error ? error.message : "修改阿里云账号名称失败");
    } finally {
      setRenameBusy(false);
    }
  };

  const runLocalAction = async (action: string, task: () => Promise<LocalAssetResult>) => {
    setLocalBusy(action);
    setLocalMessage("");
    try {
      const result = await task();
      setLocalMessage(result.message);
      setSelectedFolderId("local");
    } catch (error) {
      setLocalMessage(error instanceof Error ? error.message : `${action}失败`);
    } finally {
      setLocalBusy("");
    }
  };

  const deleteLocalAsset = async (assetId: string) => {
    setDeletingAssetId(assetId);
    setLocalMessage("");
    try {
      const result = await onDeleteLocalAsset(assetId);
      setLocalMessage(result.message);
    } catch (error) {
      setLocalMessage(error instanceof Error ? error.message : "删除本地资产失败");
    } finally {
      setDeletingAssetId("");
    }
  };

  return (
    <section className="assets-page asset-directory-layout">
      <aside className="panel asset-tree-panel">
        <div className="section-head">
          <div>
            <p className="eyebrow">Asset Directory</p>
            <h2>资产目录</h2>
          </div>
        </div>

        <div className="asset-tree" aria-label="资产目录树">
          {renderAssetFolders(assets.folders, "", {
            selectedFolderId,
            renamingFolderId,
            renameValue,
            renameBusy,
            onSelect: setSelectedFolderId,
            onStartRename: startRenamingAccount,
            onRenameValueChange: setRenameValue,
            onSubmitRename: submitAccountRename,
            onCancelRename: cancelRenamingAccount
          })}
        </div>

        <form
          className="asset-folder-form"
          onSubmit={(event) => {
            event.preventDefault();
            void submitFolder();
          }}
        >
          <label>
            <span>添加到：{selectedFolder?.name ?? "资产"}</span>
            <input
              value={newFolderName}
              onChange={(event) => setNewFolderName(event.target.value)}
              placeholder="子目录名称"
            />
          </label>
          <button className="primary-button full-width" type="submit" disabled={creating || !newFolderName.trim()}>
            <Layers3 size={18} aria-hidden="true" />
            {creating ? "添加中" : "添加子目录"}
          </button>
          {message ? <p className="asset-form-message">{message}</p> : null}
        </form>
      </aside>

      <div className="asset-directory-main">
        <article className="panel asset-provider-panel">
          <div className="section-head">
            <div>
              <p className="eyebrow">{selectedFolder?.folderType ?? "folder"}</p>
              <h2>{selectedFolder?.name ?? "资产"}</h2>
            </div>
            <span className="status-chip good">
              <Boxes size={14} aria-hidden="true" />
              {serverCount} 台服务器
            </span>
          </div>

          <div className="asset-metric-strip">
            <span>服务器 <strong>{serverCount}</strong></span>
            {visibleStats.filter((item) => item.key !== "server").map((item) => (
              <span key={item.key}>
                {item.label} <strong>{item.count}</strong>
              </span>
            ))}
          </div>

          {visibleAssets.length ? (
            <div className={`asset-table ${showLocalDelete ? "has-actions" : ""}`} role="table" aria-label={`${selectedFolder?.name ?? "资产"}资产清单`}>
              <div className="asset-table-row asset-table-head" role="row">
                <span>名称</span>
                <span>来源</span>
                <span>类型</span>
                <span>区域</span>
                <span>IP</span>
                <span>状态</span>
                {showLocalDelete ? <span>操作</span> : null}
              </div>
              {visibleAssets.map((asset) => (
                <div className="asset-table-row" role="row" key={asset.id}>
                  <AssetNameCell asset={asset} />
                  <span>{providerLabel(asset.provider)}</span>
                  <span>{asset.type}</span>
                  <span>{asset.region}</span>
                  <span>{asset.ip}</span>
                  <em className={`asset-status ${assetStatusTone(asset.status)}`}>
                    {assetStatusLabel(asset.status)}
                  </em>
                  {showLocalDelete && asset.provider === "local" ? (
                    <button
                      className="icon-danger-button"
                      title="删除本地资产"
                      onClick={() => void deleteLocalAsset(asset.id)}
                      disabled={deletingAssetId === asset.id}
                    >
                      <Trash2 size={16} aria-hidden="true" />
                    </button>
                  ) : null}
                </div>
              ))}
            </div>
          ) : (
            <div className="asset-empty">
              <Boxes size={22} aria-hidden="true" />
              <p>当前目录暂无资产，可以先添加子目录，后续接入云账号或本地资产后会挂载到这里。</p>
            </div>
          )}
        </article>

        {isAliyunFolder ? (
          <article className="panel aliyun-panel">
            <div className="section-head">
              <div>
                <p className="eyebrow">Aliyun AccessKey</p>
                <h2>阿里云资产接入</h2>
              </div>
              <span className={`status-chip ${selectedCloudAccount?.status === "connected" || selectedCloudAccount?.status === "synced" ? "good" : "warn"}`}>
                <CircleDot size={14} aria-hidden="true" />
                {selectedCloudAccount?.status ?? "未保存"}
              </span>
            </div>

            {aliyunAccounts.length ? (
              <div className="cloud-account-list">
                {aliyunAccounts.map((account) => (
                  <button
                    className={`cloud-account-select ${selectedCloudAccount?.id === account.id ? "is-active" : ""}`}
                    key={account.id}
                    onClick={() => setSelectedFolderId(account.folderId)}
                  >
                    <span>{account.name}</span>
                    <strong>{account.status}</strong>
                  </button>
                ))}
              </div>
            ) : null}

            <div className="cloud-steps">
              <button className="secondary-button" onClick={() => void runCloudAction("读取CSV", onSaveAliyunFromCSV)} disabled={!!cloudBusy}>
                1. 读取 AccessKey.csv
              </button>
              <button
                className="secondary-button"
                onClick={() => selectedCloudAccount ? void runCloudAction("测试AK", () => onTestAliyunAccount(selectedCloudAccount.id)) : undefined}
                disabled={!!cloudBusy || !selectedCloudAccount}
              >
                2. 测试 AK/SK
              </button>
              <button
                className="primary-button"
                onClick={() => selectedCloudAccount ? void runCloudAction("同步资产", () => onSyncAliyunAssets(selectedCloudAccount.id)) : undefined}
                disabled={!!cloudBusy || !selectedCloudAccount}
              >
                3. 全 Region 同步 ECS / RDS
              </button>
            </div>

            <div className="cloud-manual-form">
              <label>
                <span>账号名称</span>
                <input value={manualAccount.name} onChange={(event) => setManualAccount((current) => ({ ...current, name: event.target.value }))} />
              </label>
              <label>
                <span>AccessKey ID</span>
                <input value={manualAccount.accessKeyId} onChange={(event) => setManualAccount((current) => ({ ...current, accessKeyId: event.target.value }))} />
              </label>
              <label>
                <span>AccessKey Secret</span>
                <input type="password" value={manualAccount.accessKeySecret} onChange={(event) => setManualAccount((current) => ({ ...current, accessKeySecret: event.target.value }))} />
              </label>
              <label>
                <span>同步范围</span>
                <input value={syncScopeLabel(manualAccount.defaultRegion)} readOnly />
              </label>
              <button
                className="secondary-button"
                onClick={() => void runCloudAction("保存账号", () => onSaveAliyunAccount(manualAccount))}
                disabled={!!cloudBusy || !manualAccount.accessKeyId.trim() || !manualAccount.accessKeySecret.trim()}
              >
                保存手动填写账号
              </button>
            </div>

            {selectedCloudAccount ? (
              <div className="cloud-account-card">
                <span>{selectedCloudAccount.name}</span>
                <strong>{selectedCloudAccount.accessKeyId}</strong>
                <p>Secret：{selectedCloudAccount.secretMasked} · 同步范围：{syncScopeLabel(selectedCloudAccount.defaultRegion)}</p>
                {selectedCloudAccount.lastSyncSummary ? <p>最近同步：{selectedCloudAccount.lastSyncSummary}</p> : null}
              </div>
            ) : null}
            {cloudMessage ? <p className="asset-form-message">{cloudMessage}</p> : null}
          </article>
        ) : null}

        {isLocalFolder ? (
          <article className="panel local-panel">
            <div className="section-head">
              <div>
                <p className="eyebrow">Local Assets</p>
                <h2>本地资产导入</h2>
              </div>
              <span className="status-chip good">
                <Server size={14} aria-hidden="true" />
                PostgreSQL 持久化
              </span>
            </div>

            <div className="cloud-steps">
              <button className="secondary-button" onClick={() => void runLocalAction("CSV导入", onImportLocalAssetsFromCSV)} disabled={!!localBusy}>
                1. 导入 local-assets.csv
              </button>
              <button className="primary-button" onClick={() => void runLocalAction("自动发现", onDiscoverLocalAssets)} disabled={!!localBusy}>
                3. 自动发现配置资产
              </button>
            </div>

            <div className="local-manual-form">
              <label>
                <span>名称</span>
                <input value={manualLocalAsset.name} onChange={(event) => setManualLocalAsset((current) => ({ ...current, name: event.target.value }))} placeholder="node-prod-01" />
              </label>
              <label>
                <span>类型</span>
                <input value={manualLocalAsset.type} onChange={(event) => setManualLocalAsset((current) => ({ ...current, type: event.target.value }))} />
              </label>
              <label>
                <span>IP</span>
                <input value={manualLocalAsset.ip} onChange={(event) => setManualLocalAsset((current) => ({ ...current, ip: event.target.value }))} placeholder="192.0.2.x" />
              </label>
              <label>
                <span>环境</span>
                <input value={manualLocalAsset.environment} onChange={(event) => setManualLocalAsset((current) => ({ ...current, environment: event.target.value }))} />
              </label>
              <label>
                <span>负责人</span>
                <input value={manualLocalAsset.owner} onChange={(event) => setManualLocalAsset((current) => ({ ...current, owner: event.target.value }))} />
              </label>
              <label>
                <span>状态</span>
                <select value={manualLocalAsset.status} onChange={(event) => setManualLocalAsset((current) => ({ ...current, status: event.target.value }))}>
                  <option value="healthy">健康</option>
                  <option value="warning">需关注</option>
                </select>
              </label>
              <button
                className="secondary-button"
                onClick={() => void runLocalAction("手动新增", () => onSaveLocalAsset(manualLocalAsset))}
                disabled={!!localBusy || !manualLocalAsset.name.trim()}
              >
                2. 保存手动资产
              </button>
            </div>

            {localMessage ? <p className="asset-form-message">{localMessage}</p> : null}
          </article>
        ) : null}
      </div>
    </section>
  );
}

type AssetTreeRenderOptions = {
  selectedFolderId: string;
  renamingFolderId: string;
  renameValue: string;
  renameBusy: boolean;
  onSelect: (folderId: string) => void;
  onStartRename: (folder: AssetFolder) => void;
  onRenameValueChange: (value: string) => void;
  onSubmitRename: (folder: AssetFolder) => void;
  onCancelRename: () => void;
};

function renderAssetFolders(
  folders: AssetFolder[],
  parentId: string,
  options: AssetTreeRenderOptions,
  depth = 0
) {
  return folders
    .filter((folder) => (folder.parentId ?? "") === parentId)
    .sort((left, right) => left.sortOrder - right.sortOrder)
    .map((folder) => {
      const Icon = folder.folderType === "cloud" || folder.folderType === "provider" ? CloudCog : folder.folderType === "local" ? Server : Boxes;
      const isRenaming = options.renamingFolderId === folder.id;
      const canRename = folder.provider === "aliyun" && folder.folderType === "account";
      return (
        <div className="asset-tree-node" key={folder.id}>
          <div className="asset-tree-row" style={{ paddingLeft: `${12 + depth * 18}px` }}>
            {isRenaming ? (
              <form
                className="asset-tree-rename-form"
                onSubmit={(event) => {
                  event.preventDefault();
                  options.onSubmitRename(folder);
                }}
              >
                <input
                  className="asset-tree-name-input"
                  value={options.renameValue}
                  onChange={(event) => options.onRenameValueChange(event.target.value)}
                  autoFocus
                  aria-label="阿里云账号名称"
                />
                <button className="asset-tree-icon-button" type="submit" disabled={options.renameBusy} title="保存名称">
                  <Check size={15} aria-hidden="true" />
                </button>
                <button className="asset-tree-icon-button" type="button" onClick={options.onCancelRename} disabled={options.renameBusy} title="取消">
                  <X size={15} aria-hidden="true" />
                </button>
              </form>
            ) : (
              <>
                <button
                  className={`asset-tree-button ${options.selectedFolderId === folder.id ? "is-active" : ""}`}
                  onClick={() => options.onSelect(folder.id)}
                >
                  <Icon size={16} aria-hidden="true" />
                  <span>{folder.name}</span>
                </button>
                {canRename ? (
                  <button
                    className="asset-tree-icon-button"
                    type="button"
                    onClick={() => options.onStartRename(folder)}
                    title="修改账号名称"
                    aria-label={`修改 ${folder.name} 名称`}
                  >
                    <Pencil size={14} aria-hidden="true" />
                  </button>
                ) : null}
              </>
            )}
          </div>
          {renderAssetFolders(folders, folder.id, options, depth + 1)}
        </div>
      );
    });
}

function descendantFolderIds(folders: AssetFolder[], folderId: string) {
  const result = new Set<string>([folderId]);
  let changed = true;
  while (changed) {
    changed = false;
    for (const folder of folders) {
      if (folder.parentId && result.has(folder.parentId) && !result.has(folder.id)) {
        result.add(folder.id);
        changed = true;
      }
    }
  }
  return result;
}

function providerLabel(provider: string) {
  const labels: Record<string, string> = {
    aliyun: "阿里云",
    local: "本地"
  };
  return labels[provider] ?? provider;
}

function assetTypeStats(items: AssetInventoryItem[]) {
  const stats = new Map<string, { key: string; label: string; count: number }>();
  for (const item of items) {
    const key = assetStatsKey(item.type);
    const existing = stats.get(key);
    if (existing) {
      existing.count += 1;
    } else {
      stats.set(key, { key, label: assetStatsLabel(item.type), count: 1 });
    }
  }
  return Array.from(stats.values()).sort((left, right) => {
    if (left.key === "server") return -1;
    if (right.key === "server") return 1;
    return left.label.localeCompare(right.label, "zh-CN");
  });
}

function assetStatsKey(type: string) {
  const normalized = type.trim().toUpperCase();
  if (isServerAssetType(normalized)) return "server";
  if (normalized.startsWith("DNS_")) return "dns";
  return normalized.toLowerCase() || "unknown";
}

function assetStatsLabel(type: string) {
  const normalized = type.trim().toUpperCase();
  if (isServerAssetType(normalized)) return "服务器";
  if (normalized.startsWith("DNS_")) return "DNS";
  return normalized || "unknown";
}

function inventoryItems(inventory: AssetInventory) {
  return inventory.groups.flatMap((group) => group.items ?? []);
}

function isServerAssetType(type: string) {
  const normalized = type.trim().toUpperCase();
  return normalized === "ECS" || normalized === "RDS" || normalized === "HOST" || normalized === "SERVER" || normalized === "VM" || normalized === "CVM";
}

function AssetNameCell({ asset }: { asset: AssetInventoryItem }) {
  const href = assetURL(asset);
  if (!href) {
    return <strong>{asset.name}</strong>;
  }
  return (
    <strong>
      <a className="asset-name-link" href={href} target="_blank" rel="noreferrer">
        {asset.name}
      </a>
    </strong>
  );
}

function assetURL(asset: AssetInventoryItem) {
  if (!isDomainLike(asset.name)) {
    return "";
  }
  if (asset.type === "DNS_DOMAIN" || asset.type === "DNS_RECORD" || asset.provider === "aliyun") {
    return `https://${asset.name}`;
  }
  return "";
}

function isDomainLike(value: string) {
  return /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$/i.test(value.trim());
}

function syncScopeLabel(scope: string) {
  return scope === "all-regions" || scope === "" ? "全部 Region" : scope;
}

function assetStatusTone(status: string) {
  const normalized = status.trim().toLowerCase();
  return normalized === "healthy" || normalized === "running" || normalized === "available" || normalized === "active" ? "healthy" : "warning";
}

function assetStatusLabel(status: string) {
  if (status === "healthy") return "健康";
  if (status === "warning") return "需关注";
  return status || "unknown";
}

function updateCloudAccount(accounts: CloudAccount[], next: CloudAccount) {
  const exists = accounts.some((account) => account.id === next.id);
  if (!exists) {
    return [next, ...accounts];
  }
  return accounts.map((account) => (account.id === next.id ? next : account));
}

function updateDiagnosisTask(tasks: DiagnosisTask[], next: DiagnosisTask) {
  const exists = tasks.some((task) => task.id === next.id);
  if (!exists) {
    return [next, ...tasks];
  }
  return tasks.map((task) => (task.id === next.id ? next : task));
}

function diagnosisTaskStatusCounts(tasks: DiagnosisTask[]) {
  return tasks.reduce(
    (result, task) => ({ ...result, [task.status]: (result[task.status] ?? 0) + 1 }),
    { pending: 0, queued: 0, running: 0, completed: 0, failed: 0 } as Record<string, number>
  );
}

function diagnosisTaskStatusLabel(status: string) {
  const labels: Record<string, string> = {
    pending: "待诊断",
    queued: "已入队",
    running: "诊断中",
    completed: "已完成",
    failed: "失败"
  };
  return labels[status] ?? status;
}

function diagnosisTaskPayloadFromAlert(alert: AlertItem): DiagnosisTaskPayload {
  return {
    title: alert.title,
    source: alert.source || "dashboard_alert",
    severity: alert.level || "P2",
    priority: alert.level || "P2",
    assetId: alert.assetId,
    assetName: alert.app || alert.title,
    alertContent: alert.title,
    rawEvent: alert.rawEvent,
    context: {
      source: "dashboard_alert",
      evidenceChain: [
        { kind: "alert", label: "异常信号", value: alert.title },
        { kind: "asset", label: "关联资产", value: alert.app || alert.assetId },
        { kind: "source", label: "来源", value: alert.source }
      ]
    }
  };
}

function alertAssetLabel(alert: AlertItem) {
  return firstDisplayText(alert.title.replace(/\s+状态为\s+.+$/i, ""), alert.app, alert.assetId);
}

function diagnosisResultCards(report: DiagnosisSummary, steps: DiagnosisStep[], fallbackImpact: string) {
  const causeStep = steps.find((step) => step.kind === "cause") ?? steps[0];
  const impactStep = steps.find((step) => step.kind === "impact");
  const actionStep = steps.find((step) => step.kind === "action");
  const sections = parseNumberedDiagnosis(stripThinkText(causeStep?.content ?? ""));
  const initial = sections["初步判断"] || removeRepeatedHeading(stripThinkText(causeStep?.content ?? ""), causeStep?.title ?? "初步判断");
  const evidence = sections["证据链"];
  const action = sections["下一步动作"] || stripThinkText(actionStep?.content ?? "等待诊断报告生成排查动作。");
  const confidence = sections["置信度"] || report.confidence || "-";
  return [
    { title: "初步判断", meta: "", content: initial },
    { title: "证据链", meta: "", content: evidence || "见上方证据链。" },
    { title: "影响范围", meta: "", content: stripThinkText(impactStep?.content ?? fallbackImpact) },
    { title: "下一步动作", meta: "", content: action },
    { title: "置信度", meta: report.confidence || "-", content: confidence === report.confidence ? `负责人：${report.suggestedOwner || "待分派"}` : confidence }
  ].filter((card) => card.content.trim());
}

function parseNumberedDiagnosis(text: string) {
  const result: Record<string, string> = {};
  const pattern = /(?:^|\n|\s)(?:\d+[.、]\s*)?(初步判断|证据链|下一步动作|置信度)\s*[：:]\s*/g;
  const matches = [...text.matchAll(pattern)];
  for (let index = 0; index < matches.length; index += 1) {
    const match = matches[index];
    const title = match[1];
    const start = match.index === undefined ? 0 : match.index + match[0].length;
    const end = matches[index + 1]?.index ?? text.length;
    result[title] = cleanupDiagnosisText(text.slice(start, end));
  }
  return result;
}

function removeRepeatedHeading(text: string, heading: string) {
  return cleanupDiagnosisText(text.replace(new RegExp(`^\\s*${escapeRegExp(heading)}\\s*[：:]?\\s*`, "i"), ""));
}

function cleanupDiagnosisText(text: string) {
  return text
    .replace(/\s{2,}/g, " ")
    .replace(/^[\s\-:：、，。]+/, "")
    .replace(/[\s\-]+$/, "")
    .trim();
}

function escapeRegExp(value: string) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function diagnosisTaskObject(task: DiagnosisTask) {
  const signal = firstDisplayText(task.alertContent, task.rawEvent, task.title);
  const targetName = firstDisplayText(task.assetName, task.assetId, task.title);
  const impact = contextDisplayText(task.contextSnapshot, ["impact", "scope", "affectedApps", "apps"], "待聚合");
  return {
    signal,
    targetName,
    impact,
    summary: `${task.source} / ${task.severity} / ${diagnosisTaskStatusLabel(task.status)}`
  };
}

function diagnosisEvidenceItems(task: DiagnosisTask) {
  const items = [
    { label: "触发源", value: firstDisplayText(task.source, "-") },
    { label: "告警内容", value: firstDisplayText(task.alertContent, task.rawEvent, task.title) },
    { label: "核心资产", value: firstDisplayText(task.assetName, task.assetId, "-") },
    { label: "创建时间", value: firstDisplayText(task.createdAt, "-") }
  ];
  const changes = task.report?.relatedChanges?.filter(Boolean).join("、") ?? "";
  const sops = task.report?.relatedSops?.filter(Boolean).join("、") ?? "";
  const signalCount = contextDisplayText(task.contextSnapshot, ["signalCount"], "");
  if (signalCount) items.push({ label: "聚合信号", value: signalCount });
  if (changes) items.push({ label: "关联变更", value: changes });
  if (sops) items.push({ label: "相关 SOP", value: sops });
  return items.filter((item) => item.value && item.value !== "-");
}

function contextDisplayText(context: Record<string, unknown>, keys: string[], fallback: string): string {
  for (const key of keys) {
    const value = context[key];
    if (Array.isArray(value) && value.length) {
      return value.map((item) => shortDisplayValue(item)).filter(Boolean).join("、");
    }
    const text = shortDisplayValue(value);
    if (text) return text;
  }
  return fallback;
}

function firstDisplayText(...values: unknown[]): string {
  for (const value of values) {
    const text: string = shortDisplayValue(value);
    if (text) return text;
  }
  return "-";
}

function shortDisplayValue(value: unknown): string {
  if (value === null || value === undefined) return "";
  if (typeof value === "string") return stripThinkText(value);
  if (typeof value === "number" || typeof value === "boolean") return String(value);
  if (typeof value === "object") {
    const record = value as Record<string, unknown>;
    for (const key of ["title", "name", "assetName", "metricName", "kind"]) {
      const text = shortDisplayValue(record[key]);
      if (text) return text;
    }
  }
  return "";
}

function stripThinkText(text: string) {
  return text.replace(/<think>[\s\S]*?<\/think>/gi, "").trim();
}

function GraphPage({
  graph,
  onNodeDetail,
  onDepth
}: {
  graph: DashboardData["graph"];
  onNodeDetail: (node: GraphNode) => void;
  onDepth: () => void;
}) {
  return (
    <section className="panel page-panel">
      <div className="section-head">
        <div>
          <p className="eyebrow">Topology</p>
          <h2>资产图谱</h2>
        </div>
        <button className="ghost-button" onClick={onDepth}>
          <GitBranch size={16} aria-hidden="true" />
          三层依赖
        </button>
      </div>
      <div className="graph-stage graph-stage-large" aria-label="资产图谱详情">
        <svg className="graph-edges" viewBox="0 0 100 88" role="img" aria-label="资产依赖连线">
          {graph.edges.map((edge) => {
            const source = graph.nodes.find((node) => node.id === edge.source);
            const target = graph.nodes.find((node) => node.id === edge.target);
            if (!source || !target) return null;
            return (
              <line
                key={`${edge.source}-${edge.target}`}
                x1={source.x}
                y1={source.y}
                x2={target.x}
                y2={target.y}
                className={edge.alert ? "edge edge-alert" : "edge"}
              />
            );
          })}
        </svg>
        {graph.nodes.map((node) => (
          <button
            className={`${nodeClass(node.type)} ${node.hot ? "is-hot" : ""} ${node.alert ? "has-alert" : ""}`}
            key={node.id}
            style={{ left: `${node.x}%`, top: `${node.y}%` }}
            onClick={() => onNodeDetail(node)}
          >
            <span />
            {node.label}
          </button>
        ))}
      </div>
    </section>
  );
}

function AlertsPage({
  alerts,
  onAlertDetail,
  onDiagnose,
  diagnosing
}: {
  alerts: AlertItem[];
  onAlertDetail: (alert: AlertItem) => void;
  onDiagnose: () => void;
  diagnosing: boolean;
}) {
  return (
    <section className="panel page-panel">
      <div className="section-head">
        <div>
          <p className="eyebrow">Incident Center</p>
          <h2>告警中心</h2>
        </div>
        <button className="primary-button" onClick={onDiagnose} disabled={diagnosing}>
          <Sparkles size={18} aria-hidden="true" />
          {diagnosing ? "诊断中" : "诊断首条告警"}
        </button>
      </div>
      <div className="alert-list">
        {alerts.map((alert) => (
          <button className="alert-row" key={alert.id} onClick={() => onAlertDetail(alert)}>
            <span className={`priority priority-${alert.level.toLowerCase()}`}>{alert.level}</span>
            <div className="alert-main">
              <strong>{alert.title}</strong>
              <p>{alert.source} · {alert.app} · {alert.owner}</p>
            </div>
            <span className="alert-status">{alert.status}</span>
            <time>{alert.time}</time>
          </button>
        ))}
      </div>
    </section>
  );
}

function DiagnosisPage({
  diagnosis,
  apiStatus,
  onDiagnose,
  onReport,
  diagnosing
}: {
  diagnosis: DiagnosisSummary;
  apiStatus: "loading" | "live" | "fallback";
  onDiagnose: () => void;
  onReport: () => void;
  diagnosing: boolean;
}) {
  return (
    <section className="workspace-grid">
      <article className="panel page-panel">
        <div className="section-head">
          <div>
            <p className="eyebrow">QwQ-32B Reasoning</p>
            <h2>AI 诊断</h2>
          </div>
          <span className={`status-chip ${apiStatus === "live" ? "good" : "warn"}`}>
            <CircleDot size={14} aria-hidden="true" />
            {apiStatus}
          </span>
        </div>
        <div className="diagnosis-box">
          {diagnosis.steps.map((step) => (
            <div className={`diagnosis-step ${step.active ? "active" : ""}`} key={step.kind}>
              <BrainCircuit size={18} aria-hidden="true" />
              <div>
                <strong>{step.title}</strong>
                <p>{step.content}</p>
              </div>
            </div>
          ))}
        </div>
      </article>
      <aside className="panel page-panel">
        <div className="section-head">
          <div>
            <p className="eyebrow">Actions</p>
            <h2>诊断动作</h2>
          </div>
        </div>
        <div className="action-stack">
          <button className="primary-button full-width" onClick={onDiagnose} disabled={diagnosing}>
            <Sparkles size={18} aria-hidden="true" />
            {diagnosing ? "诊断中" : "重新诊断"}
          </button>
          <button className="secondary-button full-width" onClick={onReport}>
            生成故障报告
            <ArrowUpRight size={16} aria-hidden="true" />
          </button>
        </div>
      </aside>
    </section>
  );
}

function KnowledgePage({ onOpen }: { onOpen: (detail: DetailPanel) => void }) {
  const docs = [
    { title: "知识库待接入", desc: "后续接入真实 SOP、故障案例和运维 Runbook。" },
    { title: "监控证据待接入", desc: "后续接入 Prometheus、日志、慢查询和云监控明细。" },
    { title: "变更记录待接入", desc: "后续接入发布系统、配置变更和审批记录。" }
  ];
  return (
    <section className="panel page-panel">
      <div className="section-head">
        <div>
          <p className="eyebrow">Knowledge Base</p>
          <h2>知识库</h2>
        </div>
      </div>
      <div className="source-grid">
        {docs.map((doc) => (
          <button
            className="source-card source-card-button"
            key={doc.title}
            onClick={() => onOpen({ eyebrow: "Knowledge", title: doc.title, body: doc.desc, items: ["适用对象：SRE、DBA、应用负责人", "关联场景：告警诊断、故障复盘、变更评估"] })}
          >
            <FileText size={20} aria-hidden="true" />
            <strong>{doc.title}</strong>
            <p>{doc.desc}</p>
            <span className="source-action">查看详情 <ArrowUpRight size={14} aria-hidden="true" /></span>
          </button>
        ))}
      </div>
    </section>
  );
}

function ChangesPage({ onOpen }: { onOpen: (detail: DetailPanel) => void }) {
  const changes = [
    { title: "变更系统待接入", time: "待同步", owner: "待分派", risk: "低" }
  ];
  return (
    <section className="panel page-panel">
      <div className="section-head">
        <div>
          <p className="eyebrow">Change Log</p>
          <h2>变更记录</h2>
        </div>
      </div>
      <div className="job-table">
        {changes.map((change) => (
          <button
            className="job-row"
            key={change.title}
            onClick={() => onOpen({ eyebrow: "Change", title: change.title, body: `执行时间：${change.time}，负责人：${change.owner}`, items: [`风险等级：${change.risk}`, "已关联资产图谱和告警诊断上下文"] })}
          >
            <div>
              <strong>{change.title}</strong>
              <span>{change.time} · {change.owner}</span>
            </div>
            <span className={`job-status job-${change.risk === "高" ? "warning" : "succeeded"}`}>{change.risk}</span>
            <span>查看</span>
          </button>
        ))}
      </div>
    </section>
  );
}

function ModelSettingsPage({
  model,
  testing,
  saving,
  message,
  onTest,
  onSave,
  middlewareTesting,
  middlewareChecks,
  onMiddlewareTest
}: {
  model: ModelStatus;
  testing: boolean;
  saving: boolean;
  message: string;
  onTest: () => void;
  onSave: (values: ModelStatus) => void;
  middlewareTesting: boolean;
  middlewareChecks: MiddlewareCheck[];
  onMiddlewareTest: () => void;
}) {
  const [form, setForm] = useState<ModelStatus>(model);

  useEffect(() => {
    setForm(model);
  }, [model]);

  const updateForm = (key: keyof ModelStatus, value: string | boolean | number) => {
    setForm((current) => ({ ...current, [key]: value }));
  };

  return (
    <section className="panel page-panel">
      <div className="section-head">
        <div>
          <p className="eyebrow">Model Settings</p>
          <h2>模型设置</h2>
        </div>
        <div className="button-row">
          <button className="secondary-button" onClick={() => onSave(form)} disabled={saving}>
            <Settings size={18} aria-hidden="true" />
            {saving ? "保存中" : "保存配置"}
          </button>
          <button className="primary-button" onClick={onTest} disabled={testing}>
            <Bot size={18} aria-hidden="true" />
            {testing ? "测试中" : "测试连接"}
          </button>
        </div>
      </div>
      <div className="settings-form">
        <label>
          <span>Provider</span>
          <input value={form.provider} onChange={(event) => updateForm("provider", event.target.value)} />
        </label>
        <label>
          <span>Name</span>
          <input value={form.name} onChange={(event) => updateForm("name", event.target.value)} />
        </label>
        <label>
          <span>Model</span>
          <input value={form.model} onChange={(event) => updateForm("model", event.target.value)} />
        </label>
        <label>
          <span>Base URL</span>
          <input value={form.baseUrl} onChange={(event) => updateForm("baseUrl", event.target.value)} />
        </label>
        <label>
          <span>API Key</span>
          <input value={form.apiKey ?? ""} onChange={(event) => updateForm("apiKey", event.target.value)} />
        </label>
        <label>
          <span>Timeout Seconds</span>
          <input
            type="number"
            min="1"
            value={form.timeoutSeconds}
            onChange={(event) => updateForm("timeoutSeconds", Number(event.target.value))}
          />
        </label>
        <label className="toggle-row">
          <span>Stream Enabled</span>
          <input
            type="checkbox"
            checked={form.streamEnabled}
            onChange={(event) => updateForm("streamEnabled", event.target.checked)}
          />
        </label>
      </div>
      {message ? <div className="import-message">{message}</div> : null}

      <div className="section-head section-head-spaced">
        <div>
          <p className="eyebrow">Middleware</p>
          <h2>中间件连接</h2>
        </div>
        <button className="secondary-button" onClick={onMiddlewareTest} disabled={middlewareTesting}>
          <Database size={18} aria-hidden="true" />
          {middlewareTesting ? "测试中" : "测试中间件"}
        </button>
      </div>

      <div className="settings-grid">
        {(middlewareChecks.length ? middlewareChecks : [
          { name: "PostgreSQL", target: "未测试", online: false, latencyMs: 0, message: "点击测试中间件" },
          { name: "Redis", target: "未测试", online: false, latencyMs: 0, message: "点击测试中间件" }
        ]).map((item) => (
          <div key={item.name}>
            <span>{item.name}</span>
            <strong>{item.online ? "在线" : "未连接"} · {item.latencyMs}ms</strong>
            <p>{item.target}</p>
            <p>{item.message}</p>
          </div>
        ))}
      </div>
    </section>
  );
}

function AssetImportWorkspace({
  data,
  onCreateSource,
  onSelectSource,
  onShowJobs
}: {
  data: AssetImportCenter;
  onCreateSource: () => void;
  onSelectSource: (source: AssetImportSource) => void;
  onShowJobs: () => void;
}) {
  return (
    <>
      <section className="kpi-grid" aria-label="资产导入质量">
        {data.quality.map((item) => (
          <article className={`kpi-card tone-${item.tone}`} key={item.label}>
            <div>
              <span>{item.label}</span>
              <strong>{item.value}</strong>
            </div>
            <p>导入前校验与入库后治理</p>
          </article>
        ))}
      </section>

      <section className="import-layout">
        <article className="panel import-panel">
          <div className="section-head">
            <div>
              <p className="eyebrow">Asset Sources</p>
              <h2>导入来源</h2>
            </div>
            <button className="ghost-button" onClick={onCreateSource}>
              <UploadCloud size={16} aria-hidden="true" />
              新建来源
            </button>
          </div>

          <div className="source-grid">
            {data.sources.map((source) => {
              const Icon = sourceIcon(source.kind);
              return (
                <article className="source-card" key={source.id}>
                  <div className="source-card-head">
                    <Icon size={20} aria-hidden="true" />
                    <span className={`source-status status-${source.status}`}>{source.status}</span>
                  </div>
                  <strong>{source.name}</strong>
                  <p>{source.description}</p>
                  <div className="source-meta">
                    <span>{source.assetCount} 资产</span>
                    <span>{source.lastSync}</span>
                  </div>
                  <button className="source-action" onClick={() => onSelectSource(source)}>
                    {source.kind === "file" ? "上传文件" : "立即同步"}
                    <ArrowUpRight size={14} aria-hidden="true" />
                  </button>
                </article>
              );
            })}
          </div>
        </article>

        <aside className="panel import-panel">
          <div className="section-head">
            <div>
              <p className="eyebrow">Import Pipeline</p>
              <h2>导入链路</h2>
            </div>
            <span className="status-chip good">
              <CircleDot size={14} aria-hidden="true" />
              api live
            </span>
          </div>

          <div className="pipeline-list">
            <div><span>1</span> 来源连接</div>
            <div><span>2</span> 字段映射</div>
            <div><span>3</span> 去重合并</div>
            <div><span>4</span> 关系识别</div>
            <div><span>5</span> 入库审计</div>
          </div>
        </aside>
      </section>

      <section className="panel import-panel import-jobs">
        <div className="section-head">
          <div>
            <p className="eyebrow">Recent Jobs</p>
            <h2>最近导入任务</h2>
          </div>
          <button className="ghost-button" onClick={onShowJobs}>
            <ChevronDown size={16} aria-hidden="true" />
            全部任务
          </button>
        </div>

        <div className="job-table">
          {data.jobs.map((job) => (
            <div className="job-row" key={job.id}>
              <div>
                <strong>{job.source}</strong>
                <span>{job.fileName} · {job.started}</span>
              </div>
              <span className={`job-status job-${job.status}`}>{job.status}</span>
              <span>{job.total} 条</span>
              <span>新增 {job.created}</span>
              <span>更新 {job.updated}</span>
              <span>失败 {job.failed}</span>
            </div>
          ))}
        </div>
      </section>
    </>
  );
}

function AssetImportDialog({
  source,
  sources,
  importing,
  message,
  onSourceChange,
  onClose,
  onUpload,
  onSync
}: {
  source: AssetImportSource | null;
  sources: AssetImportSource[];
  importing: boolean;
  message: string;
  onSourceChange: (source: AssetImportSource) => void;
  onClose: () => void;
  onUpload: (file: File) => void;
  onSync: (source: AssetImportSource) => void;
}) {
  const [file, setFile] = useState<File | null>(null);
  const isFileSource = source?.kind === "file";

  return (
    <div className="modal-backdrop" role="presentation">
      <section className="import-dialog" role="dialog" aria-modal="true" aria-label="资产导入">
        <div className="section-head">
          <div>
            <p className="eyebrow">Asset Import</p>
            <h2>新建导入来源</h2>
          </div>
          <button className="icon-button" aria-label="关闭" onClick={onClose}>
            <ChevronDown size={18} aria-hidden="true" />
          </button>
        </div>

        <div className="import-form">
          <label>
            <span>导入方式</span>
            <select
              value={source?.id ?? ""}
              onChange={(event) => {
                const next = sources.find((item) => item.id === event.target.value);
                if (next) onSourceChange(next);
              }}
            >
              {sources.map((item) => (
                <option value={item.id} key={item.id}>{item.name}</option>
              ))}
            </select>
          </label>

          {isFileSource ? (
            <>
              <label>
                <span>CSV 文件</span>
                <input
                  type="file"
                  accept=".csv,text/csv"
                  onChange={(event) => setFile(event.currentTarget.files?.[0] ?? null)}
                />
              </label>
              <div className="mapping-hint">
                <strong>支持字段</strong>
                <span>id,name,type,environment,owner,status,ip,parentId</span>
                <small>必填：name、type。parentId 可用于生成资产关系。</small>
              </div>
            </>
          ) : (
            <div className="mapping-hint">
              <strong>{source?.name}</strong>
              <span>{source?.description}</span>
              <small>当前阶段会创建同步任务并刷新导入中心，后续接真实凭据配置。</small>
            </div>
          )}
        </div>

        {message ? <div className="import-message">{message}</div> : null}

        <div className="dialog-actions">
          <button className="ghost-button" onClick={onClose}>取消</button>
          <button
            className="primary-button"
            disabled={importing || (isFileSource && !file) || !source}
            onClick={() => {
              if (!source) return;
              if (isFileSource && file) {
                onUpload(file);
                return;
              }
              onSync(source);
            }}
          >
            <UploadCloud size={18} aria-hidden="true" />
            {importing ? "处理中" : isFileSource ? "上传并导入" : "开始同步"}
          </button>
        </div>
      </section>
    </div>
  );
}

function JobsDialog({ jobs, onClose }: { jobs: AssetImportJob[]; onClose: () => void }) {
  return (
    <div className="modal-backdrop" role="presentation">
      <section className="import-dialog wide-dialog" role="dialog" aria-modal="true" aria-label="全部导入任务">
        <div className="section-head">
          <div>
            <p className="eyebrow">Import Jobs</p>
            <h2>全部导入任务</h2>
          </div>
          <button className="icon-button" aria-label="关闭" onClick={onClose}>
            <ChevronDown size={18} aria-hidden="true" />
          </button>
        </div>
        <div className="job-table">
          {jobs.map((job) => (
            <div className="job-row" key={job.id}>
              <div>
                <strong>{job.source}</strong>
                <span>{job.fileName} · {job.started}</span>
              </div>
              <span className={`job-status job-${job.status}`}>{job.status}</span>
              <span>{job.total} 条</span>
              <span>新增 {job.created}</span>
              <span>更新 {job.updated}</span>
              <span>失败 {job.failed}</span>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}

function DetailDrawer({ detail, onClose }: { detail: DetailPanel; onClose: () => void }) {
  return (
    <aside className="detail-drawer" aria-label={detail.title}>
      <div className="section-head">
        <div>
          <p className="eyebrow">{detail.eyebrow}</p>
          <h2>{detail.title}</h2>
        </div>
        <button className="icon-button" aria-label="关闭详情" onClick={onClose}>
          <ChevronDown size={18} aria-hidden="true" />
        </button>
      </div>
      <p>{detail.body}</p>
      {detail.items?.length ? (
        <div className="detail-list">
          {detail.items.map((item) => (
            <span key={item}>{item}</span>
          ))}
        </div>
      ) : null}
    </aside>
  );
}
