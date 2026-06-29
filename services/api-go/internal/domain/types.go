package domain

type KPI struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Meta  string `json:"meta"`
	Tone  string `json:"tone"`
	Delta string `json:"delta"`
}

type ModelStatus struct {
	Provider       string `json:"provider"`
	Name           string `json:"name"`
	Model          string `json:"model"`
	BaseURL        string `json:"baseUrl"`
	APIKey         string `json:"apiKey,omitempty"`
	Online         bool   `json:"online"`
	FirstTokenMS   int    `json:"firstTokenMs"`
	StatusText     string `json:"statusText"`
	StreamEnabled  bool   `json:"streamEnabled"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
}

type ModelSettingsUpdateRequest struct {
	Provider       string `json:"provider"`
	Name           string `json:"name"`
	Model          string `json:"model"`
	BaseURL        string `json:"baseUrl"`
	APIKey         string `json:"apiKey"`
	StreamEnabled  bool   `json:"streamEnabled"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
}

type Overview struct {
	Environment string      `json:"environment"`
	TimeRange   string      `json:"timeRange"`
	KPIs        []KPI       `json:"kpis"`
	Model       ModelStatus `json:"model"`
}

type Alert struct {
	ID       string `json:"id"`
	Level    string `json:"level"`
	Title    string `json:"title"`
	Source   string `json:"source"`
	App      string `json:"app"`
	Owner    string `json:"owner"`
	Time     string `json:"time"`
	Status   string `json:"status"`
	AssetID  string `json:"assetId"`
	RawEvent string `json:"rawEvent"`
}

type GraphNode struct {
	ID    string  `json:"id"`
	Label string  `json:"label"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Type  string  `json:"type"`
	Hot   bool    `json:"hot,omitempty"`
	Alert bool    `json:"alert,omitempty"`
}

type GraphEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Alert  bool   `json:"alert,omitempty"`
}

type Graph struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

type DiagnosisStep struct {
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Active  bool   `json:"active,omitempty"`
}

type DiagnosisSummary struct {
	Model           string          `json:"model"`
	Streaming       bool            `json:"streaming"`
	Steps           []DiagnosisStep `json:"steps"`
	RelatedChanges  []string        `json:"relatedChanges"`
	RelatedSOPs     []string        `json:"relatedSops"`
	SuggestedOwner  string          `json:"suggestedOwner"`
	Confidence      string          `json:"confidence"`
	ContextSnapshot map[string]any  `json:"contextSnapshot"`
	GeneratedReport string          `json:"generatedReport,omitempty"`
}

type OpsSignal struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Icon  string `json:"icon"`
}

type AssetImportSource struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Status      string `json:"status"`
	LastSync    string `json:"lastSync"`
	AssetCount  int    `json:"assetCount"`
	Description string `json:"description"`
}

type AssetImportJob struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	FileName string `json:"fileName"`
	Status   string `json:"status"`
	Total    int    `json:"total"`
	Created  int    `json:"created"`
	Updated  int    `json:"updated"`
	Failed   int    `json:"failed"`
	Started  string `json:"started"`
}

type AssetImportQuality struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Tone  string `json:"tone"`
}

type AssetImportAsset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Environment string `json:"environment"`
	Owner       string `json:"owner"`
	Status      string `json:"status"`
	IP          string `json:"ip"`
	ParentID    string `json:"parentId"`
}

type AssetInventoryItem struct {
	ID          string `json:"id"`
	FolderID    string `json:"folderId"`
	Name        string `json:"name"`
	Provider    string `json:"provider"`
	Type        string `json:"type"`
	Region      string `json:"region"`
	Environment string `json:"environment"`
	IP          string `json:"ip"`
	Owner       string `json:"owner"`
	Status      string `json:"status"`
}

type CloudResource struct {
	Provider     string         `json:"provider"`
	AccountID    string         `json:"accountId"`
	ResourceType string         `json:"resourceType"`
	ResourceID   string         `json:"resourceId"`
	Name         string         `json:"name"`
	Region       string         `json:"region"`
	RawStatus    string         `json:"rawStatus"`
	IP           string         `json:"ip"`
	Raw          map[string]any `json:"raw"`
}

type AssetFolder struct {
	ID         string `json:"id"`
	ParentID   string `json:"parentId,omitempty"`
	Name       string `json:"name"`
	FolderType string `json:"folderType"`
	Provider   string `json:"provider,omitempty"`
	SortOrder  int    `json:"sortOrder"`
}

type AssetFolderCreateRequest struct {
	ParentID   string `json:"parentId"`
	Name       string `json:"name"`
	FolderType string `json:"folderType"`
}

type AssetProviderGroup struct {
	Provider    string               `json:"provider"`
	DisplayName string               `json:"displayName"`
	Total       int                  `json:"total"`
	Healthy     int                  `json:"healthy"`
	Warning     int                  `json:"warning"`
	Items       []AssetInventoryItem `json:"items"`
}

type AssetInventory struct {
	Total   int                  `json:"total"`
	Folders []AssetFolder        `json:"folders"`
	Groups  []AssetProviderGroup `json:"groups"`
}

type CloudAccount struct {
	ID              string `json:"id"`
	FolderID        string `json:"folderId"`
	Provider        string `json:"provider"`
	Name            string `json:"name"`
	AccessKeyID     string `json:"accessKeyId"`
	SecretMasked    string `json:"secretMasked"`
	DefaultRegion   string `json:"defaultRegion"`
	Status          string `json:"status"`
	LastSyncAt      string `json:"lastSyncAt,omitempty"`
	LastSyncSummary string `json:"lastSyncSummary,omitempty"`
}

type CloudAccountRequest struct {
	Name            string `json:"name"`
	AccessKeyID     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	DefaultRegion   string `json:"defaultRegion"`
}

type CloudAccountRenameRequest struct {
	Name string `json:"name"`
}

type CloudActionResult struct {
	Account   CloudAccount   `json:"account"`
	Accounts  []CloudAccount `json:"accounts,omitempty"`
	Inventory AssetInventory `json:"inventory,omitempty"`
	Message   string         `json:"message"`
}

type CloudAlarmRule struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Namespace  string         `json:"namespace"`
	MetricName string         `json:"metricName"`
	Resource   string         `json:"resource"`
	Level      string         `json:"level"`
	Status     string         `json:"status"`
	Enabled    bool           `json:"enabled"`
	Raw        map[string]any `json:"raw"`
}

type CloudAlarmEvent struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Namespace   string         `json:"namespace"`
	MetricName  string         `json:"metricName"`
	Resource    string         `json:"resource"`
	Level       string         `json:"level"`
	Status      string         `json:"status"`
	TriggeredAt string         `json:"triggeredAt"`
	Raw         map[string]any `json:"raw"`
}

type CloudAlarmResult struct {
	AccountID string            `json:"accountId"`
	Rules     []CloudAlarmRule  `json:"rules"`
	Events    []CloudAlarmEvent `json:"events"`
	Errors    []string          `json:"errors,omitempty"`
}

type CloudDiagnosisSignal struct {
	ID          string         `json:"id"`
	Kind        string         `json:"kind"`
	Severity    string         `json:"severity"`
	Title       string         `json:"title"`
	AssetID     string         `json:"assetId"`
	AssetName   string         `json:"assetName"`
	Description string         `json:"description"`
	Evidence    []string       `json:"evidence"`
	Raw         map[string]any `json:"raw,omitempty"`
}

type CloudDiagnosisSummary struct {
	RuleCount     int `json:"ruleCount"`
	EventCount    int `json:"eventCount"`
	ResourceCount int `json:"resourceCount"`
	SignalCount   int `json:"signalCount"`
}

type CloudDiagnosisContextResult struct {
	Account            CloudAccount               `json:"account"`
	CollectedAt        string                     `json:"collectedAt"`
	Summary            CloudDiagnosisSummary      `json:"summary"`
	Signals            []CloudDiagnosisSignal     `json:"signals"`
	Rules              []CloudAlarmRule           `json:"rules"`
	Events             []CloudAlarmEvent          `json:"events"`
	Resources          []CloudResource            `json:"resources"`
	DiagnosisTaskDraft DiagnosisTaskCreateRequest `json:"diagnosisTaskDraft"`
	Errors             []string                   `json:"errors,omitempty"`
}

type LocalAssetRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	IP          string `json:"ip"`
	Region      string `json:"region"`
	Environment string `json:"environment"`
	Owner       string `json:"owner"`
	Status      string `json:"status"`
}

type LocalAssetActionResult struct {
	Item      AssetInventoryItem   `json:"item,omitempty"`
	Items     []AssetInventoryItem `json:"items,omitempty"`
	Inventory AssetInventory       `json:"inventory"`
	Created   int                  `json:"created"`
	Updated   int                  `json:"updated"`
	Message   string               `json:"message"`
}

type AssetImportUploadResult struct {
	Job    AssetImportJob    `json:"job"`
	Center AssetImportCenter `json:"center"`
	Graph  Graph             `json:"graph"`
}

type AssetSourceSyncRequest struct {
	SourceID string `json:"sourceId"`
}

type MiddlewareCheck struct {
	Name      string `json:"name"`
	Target    string `json:"target"`
	Online    bool   `json:"online"`
	LatencyMS int64  `json:"latencyMs"`
	Message   string `json:"message"`
}

type MiddlewareTestResult struct {
	Items []MiddlewareCheck `json:"items"`
}

type AssetImportCenter struct {
	Sources []AssetImportSource  `json:"sources"`
	Jobs    []AssetImportJob     `json:"jobs"`
	Quality []AssetImportQuality `json:"quality"`
}

type DashboardData struct {
	Overview  Overview         `json:"overview"`
	Graph     Graph            `json:"graph"`
	Alerts    []Alert          `json:"alerts"`
	Diagnosis DiagnosisSummary `json:"diagnosis"`
	Signals   []OpsSignal      `json:"signals"`
}

type DiagnoseRequest struct {
	AlertID string         `json:"alertId"`
	Context map[string]any `json:"context"`
}

type DiagnoseResponse struct {
	TaskID    string           `json:"taskId"`
	AlertID   string           `json:"alertId"`
	Status    string           `json:"status"`
	Diagnosis DiagnosisSummary `json:"diagnosis"`
}

type DiagnosisTask struct {
	ID              string           `json:"id"`
	Source          string           `json:"source"`
	Title           string           `json:"title"`
	Severity        string           `json:"severity"`
	Status          string           `json:"status"`
	Priority        string           `json:"priority"`
	AssetID         string           `json:"assetId"`
	AssetName       string           `json:"assetName"`
	AlertContent    string           `json:"alertContent"`
	RawEvent        string           `json:"rawEvent"`
	ContextSnapshot map[string]any   `json:"contextSnapshot"`
	Report          DiagnosisSummary `json:"report,omitempty"`
	ErrorMessage    string           `json:"errorMessage,omitempty"`
	CreatedAt       string           `json:"createdAt"`
	StartedAt       string           `json:"startedAt,omitempty"`
	FinishedAt      string           `json:"finishedAt,omitempty"`
}

type DiagnosisTaskCreateRequest struct {
	Title        string         `json:"title"`
	Source       string         `json:"source"`
	Severity     string         `json:"severity"`
	Priority     string         `json:"priority"`
	AssetID      string         `json:"assetId"`
	AssetName    string         `json:"assetName"`
	AlertContent string         `json:"alertContent"`
	RawEvent     string         `json:"rawEvent"`
	Context      map[string]any `json:"context"`
}

type DiagnosisTaskListResult struct {
	Items []DiagnosisTask `json:"items"`
}

type DiagnosisTaskActionResult struct {
	Task    DiagnosisTask `json:"task"`
	Message string        `json:"message"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Messages []ChatMessage  `json:"messages"`
	Context  map[string]any `json:"context"`
}

type ChatResponse struct {
	Model   string `json:"model"`
	Message string `json:"message"`
}
