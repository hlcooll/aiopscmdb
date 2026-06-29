package store

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"aiops-cmdb/services/api-go/internal/domain"
)

var ErrNotFound = errors.New("not found")

type MemoryStore struct {
	mu            sync.RWMutex
	overview      domain.Overview
	graph         domain.Graph
	alerts        []domain.Alert
	diagnosis     domain.DiagnosisSummary
	signals       []domain.OpsSignal
	inventory     domain.AssetInventory
	cloudAccounts map[string]cloudAccountSecret
	imports       domain.AssetImportCenter
	assets        map[string]domain.AssetImportAsset
}

type cloudAccountSecret struct {
	account domain.CloudAccount
	secret  string
}

func NewMemoryStore(model domain.ModelStatus) *MemoryStore {
	return &MemoryStore{
		overview: domain.Overview{
			Environment: "生产环境",
			TimeRange:   "近 24 小时",
			KPIs: []domain.KPI{
				{Label: "活跃告警", Value: "18", Meta: "P1 2 / P2 6", Tone: "danger", Delta: "+4"},
				{Label: "受影响应用", Value: "7", Meta: "生产环境 5", Tone: "warn", Delta: "+2"},
				{Label: "资产健康度", Value: "91.6%", Meta: "较昨日 +2.1%", Tone: "good", Delta: "+2.1%"},
				{Label: "AI 已分析", Value: "42", Meta: "平均 3.8s", Tone: "ai", Delta: "+12"},
			},
			Model: model,
		},
		graph: domain.Graph{
			Nodes: []domain.GraphNode{
				{ID: "root", Label: "等待资产同步", X: 50, Y: 42, Type: "entry"},
			},
			Edges: []domain.GraphEdge{},
		},
		alerts: []domain.Alert{},
		diagnosis: domain.DiagnosisSummary{
			Model:     model.Model,
			Streaming: true,
			Steps: []domain.DiagnosisStep{
				{Kind: "cause", Title: "等待诊断任务", Content: "当前没有已完成的真实诊断任务。", Active: true},
				{Kind: "impact", Title: "影响范围", Content: "待真实任务提供影响对象。"},
				{Kind: "action", Title: "下一步动作", Content: "从资产页同步云资产与监控信号，再进入诊断任务开始分析。"},
			},
			RelatedChanges: []string{},
			RelatedSOPs:    []string{},
			SuggestedOwner: "待分派",
			Confidence:     "low",
			ContextSnapshot: map[string]any{
				"source": "empty-memory-store",
			},
		},
		signals: []domain.OpsSignal{
			{Title: "云账号", Value: "等待后端数据", Icon: "asset"},
			{Title: "资产快照", Value: "等待同步", Icon: "asset"},
			{Title: "需关注资产", Value: "等待聚合", Icon: "change"},
			{Title: "诊断任务", Value: "无已完成任务", Icon: "closure"},
		},
		inventory: domain.AssetInventory{
			Total: 0,
			Folders: []domain.AssetFolder{
				{ID: "root", Name: "资产", FolderType: "root", SortOrder: 0},
				{ID: "cloud", ParentID: "root", Name: "云", FolderType: "cloud", SortOrder: 10},
				{ID: "aliyun", ParentID: "cloud", Name: "阿里云", FolderType: "provider", Provider: "aliyun", SortOrder: 11},
				{ID: "local", ParentID: "root", Name: "本地", FolderType: "local", Provider: "local", SortOrder: 20},
			},
			Groups: []domain.AssetProviderGroup{
				{
					Provider:    "aliyun",
					DisplayName: "阿里云",
					Total:       0,
					Healthy:     0,
					Warning:     0,
					Items:       []domain.AssetInventoryItem{},
				},
				{
					Provider:    "local",
					DisplayName: "本地",
					Total:       0,
					Healthy:     0,
					Warning:     0,
					Items:       []domain.AssetInventoryItem{},
				},
			},
		},
		cloudAccounts: map[string]cloudAccountSecret{},
		assets:        map[string]domain.AssetImportAsset{},
		imports: domain.AssetImportCenter{
			Sources: []domain.AssetImportSource{
				{ID: "csv", Name: "CSV / Excel 批量导入", Kind: "file", Status: "ready", LastSync: "待上传", AssetCount: 0, Description: "适合主机、数据库、应用台账一次性导入。"},
				{ID: "cloud", Name: "云厂商资源同步", Kind: "cloud", Status: "configured", LastSync: "12 分钟前", AssetCount: 486, Description: "同步 ECS、RDS、SLB、VPC 与安全组关系。"},
				{ID: "prometheus", Name: "Prometheus 发现", Kind: "metrics", Status: "connected", LastSync: "3 分钟前", AssetCount: 214, Description: "从 targets、labels 和服务发现中识别运行中资产。"},
				{ID: "ansible", Name: "Ansible Inventory", Kind: "inventory", Status: "pending", LastSync: "未配置", AssetCount: 0, Description: "后续用于主机分组、SSH 元数据和运维标签同步。"},
			},
			Jobs: []domain.AssetImportJob{
				{ID: "job-20260622-001", Source: "云厂商资源同步", FileName: "aliyun-prod", Status: "succeeded", Total: 486, Created: 28, Updated: 458, Failed: 0, Started: "12 分钟前"},
				{ID: "job-20260622-002", Source: "Prometheus 发现", FileName: "prod-targets", Status: "running", Total: 214, Created: 9, Updated: 183, Failed: 0, Started: "3 分钟前"},
				{ID: "job-20260621-019", Source: "CSV / Excel 批量导入", FileName: "database-assets.xlsx", Status: "warning", Total: 73, Created: 11, Updated: 57, Failed: 5, Started: "昨天 18:40"},
			},
			Quality: []domain.AssetImportQuality{
				{Label: "字段完整率", Value: "94.2%", Tone: "good"},
				{Label: "关系识别率", Value: "81.7%", Tone: "ai"},
				{Label: "重复资产", Value: "12", Tone: "warn"},
				{Label: "待人工确认", Value: "5", Tone: "danger"},
			},
		},
	}
}

func (s *MemoryStore) SaveAliyunAccount(req domain.CloudAccountRequest) (domain.CloudAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name := strings.TrimSpace(req.Name)
	accessKeyID := strings.TrimSpace(req.AccessKeyID)
	accessKeySecret := strings.TrimSpace(req.AccessKeySecret)
	region := strings.TrimSpace(req.DefaultRegion)
	if name == "" {
		name = "阿里云账号"
	}
	if region == "" {
		region = "all-regions"
	}
	if accessKeyID == "" || accessKeySecret == "" {
		return domain.CloudAccount{}, errors.New("accessKeyId and accessKeySecret are required")
	}
	id := aliyunAccountID(accessKeyID)
	account := domain.CloudAccount{
		ID:            id,
		FolderID:      id,
		Provider:      "aliyun",
		Name:          name,
		AccessKeyID:   accessKeyID,
		SecretMasked:  maskSecret(accessKeySecret),
		DefaultRegion: region,
		Status:        "saved",
	}
	s.cloudAccounts[account.ID] = cloudAccountSecret{account: account, secret: accessKeySecret}
	return account, nil
}

func (s *MemoryStore) AliyunAccount() (domain.CloudAccount, string, error) {
	return s.AliyunAccountByID("aliyun-default")
}

func (s *MemoryStore) AliyunAccounts() []domain.CloudAccount {
	s.mu.RLock()
	defer s.mu.RUnlock()
	accounts := make([]domain.CloudAccount, 0, len(s.cloudAccounts))
	for _, saved := range s.cloudAccounts {
		accounts = append(accounts, saved.account)
	}
	return accounts
}

func (s *MemoryStore) AliyunAccountByID(id string) (domain.CloudAccount, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	saved, ok := s.cloudAccounts[id]
	if !ok {
		return domain.CloudAccount{}, "", ErrNotFound
	}
	return saved.account, saved.secret, nil
}

func (s *MemoryStore) RenameAliyunAccountByID(id string, name string) (domain.CloudAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.CloudAccount{}, errors.New("name is required")
	}
	saved, ok := s.cloudAccounts[id]
	if !ok {
		return domain.CloudAccount{}, ErrNotFound
	}
	saved.account.Name = name
	s.cloudAccounts[saved.account.ID] = saved
	return saved.account, nil
}

func (s *MemoryStore) UpdateAliyunAccountStatus(status string) (domain.CloudAccount, error) {
	return s.UpdateAliyunAccountStatusByID("aliyun-default", status)
}

func (s *MemoryStore) UpdateAliyunAccountStatusByID(id string, status string) (domain.CloudAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	saved, ok := s.cloudAccounts[id]
	if !ok {
		return domain.CloudAccount{}, ErrNotFound
	}
	saved.account.Status = status
	s.cloudAccounts[saved.account.ID] = saved
	return saved.account, nil
}

func (s *MemoryStore) UpsertAliyunAssets(account domain.CloudAccount, ecs []domain.AssetInventoryItem, rds []domain.AssetInventoryItem) domain.AssetInventory {
	s.mu.Lock()
	defer s.mu.Unlock()

	items := make([]domain.AssetInventoryItem, 0, len(ecs)+len(rds))
	items = append(items, ecs...)
	items = append(items, rds...)
	for index := range items {
		items[index].FolderID = account.FolderID
	}
	s.ensureAliyunAccountFolderLocked(account)
	for index := range s.inventory.Groups {
		if s.inventory.Groups[index].Provider == "aliyun" {
			existing := make([]domain.AssetInventoryItem, 0, len(s.inventory.Groups[index].Items)+len(items))
			for _, item := range s.inventory.Groups[index].Items {
				if item.FolderID != account.FolderID {
					existing = append(existing, item)
				}
			}
			existing = append(existing, items...)
			s.inventory.Groups[index].Items = existing
			s.inventory.Groups[index].Total = len(existing)
			s.inventory.Groups[index].Healthy, s.inventory.Groups[index].Warning = countAssetHealth(existing)
			break
		}
	}
	s.inventory.Total = 0
	for _, group := range s.inventory.Groups {
		s.inventory.Total += group.Total
	}
	saved, ok := s.cloudAccounts[account.ID]
	if !ok {
		saved = cloudAccountSecret{account: account}
	}
	saved.account.Status = "synced"
	saved.account.LastSyncAt = "刚刚"
	saved.account.LastSyncSummary = fmt.Sprintf("全 Region 同步：ECS %d / RDS %d", len(ecs), len(rds))
	s.cloudAccounts[account.ID] = saved
	return cloneAssetInventory(s.inventory)
}

func (s *MemoryStore) AssetInventory() domain.AssetInventory {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneAssetInventory(s.inventory)
}

func (s *MemoryStore) AssetInventoryWithExternal(accounts []domain.CloudAccount, localAssets []domain.AssetInventoryItem, cloudAssets []domain.AssetInventoryItem) domain.AssetInventory {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inventory := cloneAssetInventory(s.inventory)
	inventory = withAliyunAccountFolders(inventory, accounts)
	inventory = withCloudAssets(inventory, cloudAssets)
	return withLocalAssets(inventory, localAssets)
}

func (s *MemoryStore) AddAssetFolder(req domain.AssetFolderCreateRequest) (domain.AssetInventory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name := strings.TrimSpace(req.Name)
	parentID := strings.TrimSpace(req.ParentID)
	if name == "" || parentID == "" {
		return domain.AssetInventory{}, errors.New("parentId and name are required")
	}
	parentFound := false
	for _, folder := range s.inventory.Folders {
		if folder.ID == parentID {
			parentFound = true
			break
		}
	}
	if !parentFound {
		return domain.AssetInventory{}, ErrNotFound
	}

	folderType := strings.TrimSpace(req.FolderType)
	if folderType == "" {
		folderType = "custom"
	}
	s.inventory.Folders = append(s.inventory.Folders, domain.AssetFolder{
		ID:         "folder-" + time.Now().Format("20060102150405"),
		ParentID:   parentID,
		Name:       name,
		FolderType: folderType,
		SortOrder:  len(s.inventory.Folders) + 1,
	})
	return cloneAssetInventory(s.inventory), nil
}

func (s *MemoryStore) Dashboard() domain.DashboardData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return domain.DashboardData{
		Overview:  s.overview,
		Graph:     s.graph,
		Alerts:    append([]domain.Alert(nil), s.alerts...),
		Diagnosis: s.diagnosis,
		Signals:   append([]domain.OpsSignal(nil), s.signals...),
	}
}

func (s *MemoryStore) Overview() domain.Overview {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.overview
}

func (s *MemoryStore) Graph() domain.Graph {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.graph
}

func (s *MemoryStore) Alerts() []domain.Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Alert(nil), s.alerts...)
}

func (s *MemoryStore) AlertByID(id string) (domain.Alert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, alert := range s.alerts {
		if alert.ID == id {
			return alert, nil
		}
	}
	return domain.Alert{}, ErrNotFound
}

func (s *MemoryStore) Diagnosis() domain.DiagnosisSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.diagnosis
}

func (s *MemoryStore) ModelStatus() domain.ModelStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.overview.Model
}

func (s *MemoryStore) SetModelStatus(model domain.ModelStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.overview.Model = model
	s.diagnosis.Model = model.Model
}

func (s *MemoryStore) AssetImportCenter() domain.AssetImportCenter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneImportCenter(s.imports)
}

func (s *MemoryStore) ImportAssets(fileName string, assets []domain.AssetImportAsset, failed int) domain.AssetImportUploadResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	created := 0
	updated := 0
	for index, asset := range assets {
		if _, exists := s.assets[asset.ID]; exists {
			updated++
		} else {
			created++
		}
		s.assets[asset.ID] = asset
		s.upsertGraphNode(asset, index)
		if asset.ParentID != "" {
			s.upsertGraphEdge(asset.ParentID, asset.ID)
		}
	}

	status := "succeeded"
	if failed > 0 {
		status = "warning"
	}
	job := domain.AssetImportJob{
		ID:       "job-" + time.Now().Format("20060102-150405"),
		Source:   "CSV / Excel 批量导入",
		FileName: fileName,
		Status:   status,
		Total:    len(assets) + failed,
		Created:  created,
		Updated:  updated,
		Failed:   failed,
		Started:  "刚刚",
	}

	s.imports.Jobs = append([]domain.AssetImportJob{job}, s.imports.Jobs...)
	for i := range s.imports.Sources {
		if s.imports.Sources[i].ID == "csv" {
			s.imports.Sources[i].Status = "connected"
			s.imports.Sources[i].LastSync = "刚刚"
			s.imports.Sources[i].AssetCount += created
			break
		}
	}
	s.refreshImportQuality()

	return domain.AssetImportUploadResult{
		Job:    job,
		Center: cloneImportCenter(s.imports),
		Graph:  s.graph,
	}
}

func (s *MemoryStore) SyncAssetSource(sourceID string) (domain.AssetImportUploadResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sourceIndex := -1
	for i, source := range s.imports.Sources {
		if source.ID == sourceID {
			sourceIndex = i
			break
		}
	}
	if sourceIndex < 0 {
		return domain.AssetImportUploadResult{}, ErrNotFound
	}

	source := s.imports.Sources[sourceIndex]
	added := 3
	if source.ID == "csv" {
		added = 0
	}
	source.Status = "connected"
	source.LastSync = "刚刚"
	source.AssetCount += added
	s.imports.Sources[sourceIndex] = source

	job := domain.AssetImportJob{
		ID:       "job-" + time.Now().Format("20060102-150405"),
		Source:   source.Name,
		FileName: source.ID + "-sync",
		Status:   "succeeded",
		Total:    added,
		Created:  added,
		Updated:  source.AssetCount,
		Failed:   0,
		Started:  "刚刚",
	}
	s.imports.Jobs = append([]domain.AssetImportJob{job}, s.imports.Jobs...)
	s.refreshImportQuality()

	return domain.AssetImportUploadResult{
		Job:    job,
		Center: cloneImportCenter(s.imports),
		Graph:  s.graph,
	}, nil
}

func (s *MemoryStore) upsertGraphNode(asset domain.AssetImportAsset, index int) {
	nodeType := normalizeGraphType(asset.Type)
	for i := range s.graph.Nodes {
		if s.graph.Nodes[i].ID == asset.ID {
			s.graph.Nodes[i].Label = asset.Name
			s.graph.Nodes[i].Type = nodeType
			return
		}
	}

	x, y := s.nextGraphPosition(index)
	s.graph.Nodes = append(s.graph.Nodes, domain.GraphNode{
		ID:    asset.ID,
		Label: asset.Name,
		X:     x,
		Y:     y,
		Type:  nodeType,
	})
}

func (s *MemoryStore) nextGraphPosition(index int) (float64, float64) {
	candidates := []struct {
		x float64
		y float64
	}{
		{76, 82},
		{76, 18},
		{16, 84},
		{16, 18},
		{46, 84},
		{72, 84},
		{18, 52},
		{76, 50},
		{48, 18},
		{36, 60},
	}
	start := index % len(candidates)
	for offset := 0; offset < len(candidates); offset++ {
		candidate := candidates[(start+offset)%len(candidates)]
		if s.graphPositionIsFree(candidate.x, candidate.y) {
			return candidate.x, candidate.y
		}
	}
	candidate := candidates[start]
	return candidate.x, candidate.y
}

func (s *MemoryStore) graphPositionIsFree(x float64, y float64) bool {
	for _, node := range s.graph.Nodes {
		if absFloat(node.X-x) < 14 && absFloat(node.Y-y) < 12 {
			return false
		}
	}
	return true
}

func absFloat(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

func (s *MemoryStore) upsertGraphEdge(source string, target string) {
	for _, edge := range s.graph.Edges {
		if edge.Source == source && edge.Target == target {
			return
		}
	}
	s.graph.Edges = append(s.graph.Edges, domain.GraphEdge{Source: source, Target: target})
}

func (s *MemoryStore) refreshImportQuality() {
	total := 0
	failed := 0
	for _, job := range s.imports.Jobs {
		total += job.Total
		failed += job.Failed
	}
	completeness := "100%"
	if total > 0 {
		completeness = formatPercent(total-failed, total)
	}
	s.imports.Quality = []domain.AssetImportQuality{
		{Label: "字段完整率", Value: completeness, Tone: "good"},
		{Label: "关系识别率", Value: "83.5%", Tone: "ai"},
		{Label: "重复资产", Value: countUpdatedJobs(s.imports.Jobs), Tone: "warn"},
		{Label: "待人工确认", Value: intString(failed), Tone: "danger"},
	}
}

func cloneImportCenter(center domain.AssetImportCenter) domain.AssetImportCenter {
	return domain.AssetImportCenter{
		Sources: append([]domain.AssetImportSource(nil), center.Sources...),
		Jobs:    append([]domain.AssetImportJob(nil), center.Jobs...),
		Quality: append([]domain.AssetImportQuality(nil), center.Quality...),
	}
}

func cloneAssetInventory(inventory domain.AssetInventory) domain.AssetInventory {
	groups := make([]domain.AssetProviderGroup, len(inventory.Groups))
	for index, group := range inventory.Groups {
		groups[index] = group
		groups[index].Items = append([]domain.AssetInventoryItem(nil), group.Items...)
	}
	return domain.AssetInventory{
		Total:   inventory.Total,
		Folders: append([]domain.AssetFolder(nil), inventory.Folders...),
		Groups:  groups,
	}
}

func (s *MemoryStore) ensureAliyunAccountFolderLocked(account domain.CloudAccount) {
	if account.FolderID == "" {
		return
	}
	for _, folder := range s.inventory.Folders {
		if folder.ID == account.FolderID {
			return
		}
	}
	s.inventory.Folders = append(s.inventory.Folders, domain.AssetFolder{
		ID:         account.FolderID,
		ParentID:   "aliyun",
		Name:       account.Name,
		FolderType: "account",
		Provider:   "aliyun",
		SortOrder:  len(s.inventory.Folders) + 1,
	})
}

func withAliyunAccountFolders(inventory domain.AssetInventory, accounts []domain.CloudAccount) domain.AssetInventory {
	for _, account := range accounts {
		if account.FolderID == "" {
			continue
		}
		exists := false
		for _, folder := range inventory.Folders {
			if folder.ID == account.FolderID {
				exists = true
				break
			}
		}
		if exists {
			continue
		}
		inventory.Folders = append(inventory.Folders, domain.AssetFolder{
			ID:         account.FolderID,
			ParentID:   "aliyun",
			Name:       account.Name,
			FolderType: "account",
			Provider:   "aliyun",
			SortOrder:  len(inventory.Folders) + 1,
		})
		inventory = appendChildFolder(inventory, account.FolderID+"-compute", account.FolderID, "ECS/RDS", "resource-group", "aliyun")
		inventory = appendChildFolder(inventory, account.FolderID+"-dns", account.FolderID, "DNS", "resource-group", "aliyun")
	}
	return inventory
}

func appendChildFolder(inventory domain.AssetInventory, id string, parentID string, name string, folderType string, provider string) domain.AssetInventory {
	for _, folder := range inventory.Folders {
		if folder.ID == id {
			return inventory
		}
	}
	inventory.Folders = append(inventory.Folders, domain.AssetFolder{
		ID:         id,
		ParentID:   parentID,
		Name:       name,
		FolderType: folderType,
		Provider:   provider,
		SortOrder:  len(inventory.Folders) + 1,
	})
	return inventory
}

func withCloudAssets(inventory domain.AssetInventory, items []domain.AssetInventoryItem) domain.AssetInventory {
	for index := range inventory.Groups {
		if inventory.Groups[index].Provider != "aliyun" {
			continue
		}
		inventory.Groups[index].Items = append([]domain.AssetInventoryItem(nil), items...)
		inventory.Groups[index].Total = countServerAssets(items)
		inventory.Groups[index].Healthy, inventory.Groups[index].Warning = countAssetHealth(items)
		break
	}
	return inventory
}

func withLocalAssets(inventory domain.AssetInventory, items []domain.AssetInventoryItem) domain.AssetInventory {
	for index := range items {
		items[index].FolderID = "local"
		items[index].Provider = "local"
	}
	for index := range inventory.Groups {
		if inventory.Groups[index].Provider == "local" {
			inventory.Groups[index].Items = append([]domain.AssetInventoryItem(nil), items...)
			inventory.Groups[index].Total = countServerAssets(items)
			inventory.Groups[index].Healthy, inventory.Groups[index].Warning = countAssetHealth(items)
			break
		}
	}
	inventory.Total = 0
	for _, group := range inventory.Groups {
		inventory.Total += group.Total
	}
	return inventory
}

func countServerAssets(items []domain.AssetInventoryItem) int {
	total := 0
	for _, item := range items {
		if isServerAssetType(item.Type) {
			total++
		}
	}
	return total
}

func isServerAssetType(assetType string) bool {
	switch strings.ToLower(strings.TrimSpace(assetType)) {
	case "ecs", "host", "server", "vm", "cvm":
		return true
	default:
		return false
	}
}

func countAssetHealth(items []domain.AssetInventoryItem) (int, int) {
	healthy := 0
	warning := 0
	for _, item := range items {
		switch strings.ToLower(strings.TrimSpace(item.Status)) {
		case "healthy", "running", "available", "active":
			healthy++
		default:
			warning++
		}
	}
	return healthy, warning
}

func normalizeGraphType(assetType string) string {
	switch strings.ToLower(assetType) {
	case "app", "application", "service":
		return "app"
	case "db", "database", "mysql", "postgres":
		return "db"
	case "redis", "mq", "middleware":
		return "middleware"
	case "domain", "entry", "gateway":
		return "entry"
	default:
		return "host"
	}
}

func formatPercent(part int, total int) string {
	if total == 0 {
		return "100%"
	}
	value := float64(part) / float64(total) * 100
	return fmt.Sprintf("%.1f%%", value)
}

func countUpdatedJobs(jobs []domain.AssetImportJob) string {
	total := 0
	for _, job := range jobs {
		total += job.Updated
	}
	return intString(total)
}

func intString(value int) string {
	return strconv.Itoa(value)
}

func maskSecret(secret string) string {
	if len(secret) <= 8 {
		return "********"
	}
	return secret[:4] + "****" + secret[len(secret)-4:]
}
