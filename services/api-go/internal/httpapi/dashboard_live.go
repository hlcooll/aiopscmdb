package httpapi

import (
	"strconv"
	"strings"

	"aiops-cmdb/services/api-go/internal/domain"
)

func buildLiveDashboard(model domain.ModelStatus, accounts []domain.CloudAccount, assets []domain.AssetInventoryItem, tasks []domain.DiagnosisTask) domain.DashboardData {
	serverCount := 0
	warningCount := 0
	for _, asset := range assets {
		if isDashboardServer(asset.Type) {
			serverCount++
		}
		if !dashboardAssetHealthy(asset) {
			warningCount++
		}
	}
	return domain.DashboardData{
		Overview: domain.Overview{
			Environment: "生产环境",
			TimeRange:   "近 24 小时",
			KPIs: []domain.KPI{
				{Label: "资产服务器", Value: strconv.Itoa(serverCount), Meta: "ECS / RDS / 本地服务器", Tone: "good", Delta: ""},
				{Label: "云账号", Value: strconv.Itoa(len(accounts)), Meta: "阿里云已接入账号", Tone: "ai", Delta: ""},
				{Label: "需关注资产", Value: strconv.Itoa(warningCount), Meta: "非 Running / Available / ENABLE", Tone: "warn", Delta: ""},
				{Label: "诊断任务", Value: strconv.Itoa(len(tasks)), Meta: dashboardTaskMeta(tasks), Tone: "ai", Delta: ""},
			},
			Model: model,
		},
		Graph:     dashboardGraph(assets),
		Alerts:    dashboardAlerts(assets),
		Diagnosis: dashboardDiagnosis(model, tasks),
		Signals:   dashboardSignals(accounts, assets, tasks, warningCount),
	}
}

func dashboardGraph(assets []domain.AssetInventoryItem) domain.Graph {
	nodes := []domain.GraphNode{
		{ID: "aliyun", Label: "阿里云", X: 50, Y: 10, Type: "entry"},
	}
	edges := []domain.GraphEdge{}
	positions := [][2]float64{{22, 34}, {50, 34}, {78, 34}, {22, 62}, {50, 62}, {78, 62}, {36, 82}, {64, 82}}
	count := 0
	for _, asset := range assets {
		if count >= len(positions) {
			break
		}
		if strings.TrimSpace(asset.Name) == "" {
			continue
		}
		id := "asset-" + strconv.Itoa(count)
		nodes = append(nodes, domain.GraphNode{
			ID:    id,
			Label: asset.Name,
			X:     positions[count][0],
			Y:     positions[count][1],
			Type:  strings.ToLower(asset.Type),
			Alert: !dashboardAssetHealthy(asset),
		})
		edges = append(edges, domain.GraphEdge{Source: "aliyun", Target: id, Alert: !dashboardAssetHealthy(asset)})
		count++
	}
	return domain.Graph{Nodes: nodes, Edges: edges}
}

func dashboardAlerts(assets []domain.AssetInventoryItem) []domain.Alert {
	alerts := []domain.Alert{}
	for _, asset := range assets {
		if dashboardAssetHealthy(asset) {
			continue
		}
		alerts = append(alerts, domain.Alert{
			ID:       "asset-" + asset.ID,
			Level:    "P2",
			Title:    asset.Name + " 状态为 " + asset.Status,
			Source:   asset.Provider,
			App:      asset.Type,
			Owner:    asset.Owner,
			Time:     "资产同步快照",
			Status:   "待聚合诊断",
			AssetID:  asset.ID,
			RawEvent: asset.Status,
		})
		if len(alerts) >= 6 {
			break
		}
	}
	return alerts
}

func dashboardDiagnosis(model domain.ModelStatus, tasks []domain.DiagnosisTask) domain.DiagnosisSummary {
	for _, task := range tasks {
		if task.Status == "completed" && task.Report.Steps != nil {
			return task.Report
		}
	}
	return domain.DiagnosisSummary{
		Model:     model.Model,
		Streaming: model.StreamEnabled,
		Steps: []domain.DiagnosisStep{
			{Kind: "cause", Title: "等待诊断任务", Content: "当前没有已完成的真实诊断任务。请先从阿里云聚合信号或资产异常创建诊断任务。", Active: true},
			{Kind: "impact", Title: "影响范围", Content: "待真实任务提供影响对象。"},
			{Kind: "action", Title: "下一步动作", Content: "从资产页同步云资产与监控信号，再进入诊断任务开始分析。"},
		},
		RelatedChanges:  []string{},
		RelatedSOPs:     []string{},
		SuggestedOwner:  "待分派",
		Confidence:      "low",
		ContextSnapshot: map[string]any{"source": "live-dashboard-empty"},
	}
}

func dashboardSignals(accounts []domain.CloudAccount, assets []domain.AssetInventoryItem, tasks []domain.DiagnosisTask, warningCount int) []domain.OpsSignal {
	return []domain.OpsSignal{
		{Title: "云账号", Value: strconv.Itoa(len(accounts)) + " 个阿里云账号", Icon: "asset"},
		{Title: "资产快照", Value: strconv.Itoa(len(assets)) + " 条已同步资产", Icon: "asset"},
		{Title: "需关注资产", Value: strconv.Itoa(warningCount) + " 条非健康状态", Icon: "change"},
		{Title: "诊断任务", Value: dashboardTaskMeta(tasks), Icon: "closure"},
	}
}

func dashboardTaskMeta(tasks []domain.DiagnosisTask) string {
	completed := 0
	running := 0
	for _, task := range tasks {
		switch task.Status {
		case "completed":
			completed++
		case "queued", "running":
			running++
		}
	}
	return "已完成 " + strconv.Itoa(completed) + " / 处理中 " + strconv.Itoa(running)
}

func isDashboardServer(assetType string) bool {
	switch strings.ToUpper(strings.TrimSpace(assetType)) {
	case "ECS", "RDS", "SERVER", "HOST", "VM":
		return true
	default:
		return false
	}
}

func dashboardAssetHealthy(asset domain.AssetInventoryItem) bool {
	status := strings.ToLower(strings.TrimSpace(asset.Status))
	return status == "running" || status == "available" || status == "enable" || status == "enabled" || status == "managed" || status == "healthy"
}
