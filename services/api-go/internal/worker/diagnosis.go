package worker

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"aiops-cmdb/services/api-go/internal/ai"
	"aiops-cmdb/services/api-go/internal/domain"
	"aiops-cmdb/services/api-go/internal/queue"
	"aiops-cmdb/services/api-go/internal/store"
)

type DiagnosisWorker struct {
	tasks    *store.DiagnosisTaskStore
	queue    *queue.RedisStream
	aiClient *ai.Client
	model    func() domain.ModelStatus
}

func NewDiagnosisWorker(tasks *store.DiagnosisTaskStore, q *queue.RedisStream, aiClient *ai.Client, model func() domain.ModelStatus) *DiagnosisWorker {
	return &DiagnosisWorker{tasks: tasks, queue: q, aiClient: aiClient, model: model}
}

func (w *DiagnosisWorker) Run(ctx context.Context) {
	if w == nil || w.tasks == nil || w.queue == nil || w.aiClient == nil {
		return
	}
	if err := w.queue.EnsureGroup(ctx); err != nil {
		log.Printf("diagnosis worker disabled: redis stream group unavailable: %v", err)
		return
	}
	log.Printf("diagnosis worker consuming %s", queue.DiagnosisTaskStream)
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		messages, err := w.queue.ReadDiagnosisTasks(ctx)
		if err != nil {
			log.Printf("diagnosis worker read failed: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}
		for _, message := range messages {
			taskID, _ := message.Values["task_id"].(string)
			if strings.TrimSpace(taskID) == "" {
				_ = w.queue.AckDiagnosisTask(ctx, message.ID)
				continue
			}
			if err := w.handle(ctx, taskID); err != nil {
				log.Printf("diagnosis task %s failed: %v", taskID, err)
			}
			if err := w.queue.AckDiagnosisTask(ctx, message.ID); err != nil {
				log.Printf("diagnosis task ack failed: %v", err)
			}
		}
	}
}

func (w *DiagnosisWorker) handle(ctx context.Context, taskID string) error {
	task, err := w.tasks.MarkRunning(ctx, taskID)
	if err != nil {
		return err
	}
	fallback := fallbackDiagnosis(task, w.model())
	report, err := w.aiClient.Diagnose(ctx, taskAlert(task), fallback)
	if err != nil {
		_, _ = w.tasks.Fail(ctx, task.ID, err.Error())
		return err
	}
	report = cleanDiagnosisReport(report)
	if strings.TrimSpace(report.GeneratedReport) == "" {
		report.GeneratedReport = buildReportText(report)
	}
	_, err = w.tasks.Complete(ctx, task.ID, report)
	return err
}

func taskAlert(task domain.DiagnosisTask) domain.Alert {
	return domain.Alert{
		ID:       task.ID,
		Level:    task.Severity,
		Title:    task.Title,
		Source:   task.Source,
		App:      task.AssetName,
		Owner:    "待分派",
		Time:     task.CreatedAt,
		Status:   task.Status,
		AssetID:  task.AssetID,
		RawEvent: task.RawEvent,
	}
}

func fallbackDiagnosis(task domain.DiagnosisTask, model domain.ModelStatus) domain.DiagnosisSummary {
	contextSnapshot := map[string]any{
		"taskId":           task.ID,
		"source":           task.Source,
		"severity":         task.Severity,
		"assetId":          task.AssetID,
		"assetName":        task.AssetName,
		"alertContent":     task.AlertContent,
		"rawEvent":         task.RawEvent,
		"diagnosisObject":  diagnosisObject(task),
		"evidenceChain":    evidenceChain(task),
		"collectionStatus": collectionStatus(task),
	}
	for key, value := range task.ContextSnapshot {
		contextSnapshot[key] = value
	}
	return domain.DiagnosisSummary{
		Model:     model.Model,
		Streaming: model.StreamEnabled,
		Steps: []domain.DiagnosisStep{
			{Kind: "cause", Title: "初步判断", Content: fmt.Sprintf("%s 触发 %s 级诊断任务，当前先按证据链聚合，不直接下根因结论。", taskDisplayName(task), task.Severity), Active: true},
			{Kind: "impact", Title: "影响范围", Content: impactFromContext(task)},
			{Kind: "action", Title: "下一步动作", Content: actionFromContext(task)},
		},
		RelatedChanges:  relatedStringList(task.ContextSnapshot, "relatedChanges", "changes", "recentChanges"),
		RelatedSOPs:     relatedStringList(task.ContextSnapshot, "relatedSops", "sops"),
		SuggestedOwner:  "SRE",
		Confidence:      confidenceFromContext(task),
		ContextSnapshot: contextSnapshot,
		GeneratedReport: "",
	}
}

func diagnosisObject(task domain.DiagnosisTask) map[string]any {
	return map[string]any{
		"taskId":    task.ID,
		"title":     task.Title,
		"target":    firstText(task.AssetName, task.AssetID, task.Title),
		"severity":  task.Severity,
		"source":    task.Source,
		"rawEvent":  task.RawEvent,
		"createdAt": task.CreatedAt,
	}
}

func evidenceChain(task domain.DiagnosisTask) []map[string]any {
	items := []map[string]any{
		{"kind": "task", "label": "诊断任务", "value": task.Title},
		{"kind": "source", "label": "触发源", "value": task.Source},
		{"kind": "asset", "label": "诊断对象", "value": firstText(task.AssetName, task.AssetID, "待识别")},
	}
	if strings.TrimSpace(task.AlertContent) != "" {
		items = append(items, map[string]any{"kind": "alert", "label": "告警内容", "value": task.AlertContent})
	}
	if signals, ok := task.ContextSnapshot["signals"].([]any); ok && len(signals) > 0 {
		limit := len(signals)
		if limit > 5 {
			limit = 5
		}
		for index := 0; index < limit; index++ {
			items = append(items, map[string]any{"kind": "signal", "label": "聚合信号", "value": signals[index]})
		}
	}
	return items
}

func collectionStatus(task domain.DiagnosisTask) map[string]any {
	hasSignals := numericContext(task.ContextSnapshot, "signalCount") > 0
	hasEvents := numericContext(task.ContextSnapshot, "eventCount") > 0
	return map[string]any{
		"hasAggregatedSignals": hasSignals,
		"hasAlarmEvents":       hasEvents,
		"hasMetrics":           false,
		"hasLogs":              false,
		"hasSlowSQL":           false,
		"note":                 "当前版本先聚合任务、云告警事件和资产快照；Prometheus、日志、慢 SQL 后续接入。",
	}
}

func impactFromContext(task domain.DiagnosisTask) string {
	for _, key := range []string{"impact", "affectedApps", "apps", "scope"} {
		if text := contextText(task.ContextSnapshot, key); text != "" {
			return text
		}
	}
	return "待验证：当前任务没有明确影响范围。"
}

func actionFromContext(task domain.DiagnosisTask) string {
	if task.Source == "aliyun_context" || numericContext(task.ContextSnapshot, "signalCount") > 0 {
		return "先核对聚合信号是否仍在持续，再查看关联云资源监控曲线，并补充日志、慢 SQL 或发布记录。"
	}
	return "先补充真实指标曲线、日志或变更证据；证据不足时不直接给出回滚结论。"
}

func confidenceFromContext(task domain.DiagnosisTask) string {
	if numericContext(task.ContextSnapshot, "eventCount") > 0 || numericContext(task.ContextSnapshot, "signalCount") > 0 {
		return "medium"
	}
	return "low"
}

func relatedStringList(context map[string]any, keys ...string) []string {
	for _, key := range keys {
		value, ok := context[key]
		if !ok {
			continue
		}
		switch typed := value.(type) {
		case []string:
			return typed
		case []any:
			items := make([]string, 0, len(typed))
			for _, item := range typed {
				if text := anyText(item); text != "" {
					items = append(items, text)
				}
			}
			if len(items) > 0 {
				return items
			}
		case string:
			if strings.TrimSpace(typed) != "" {
				return []string{strings.TrimSpace(typed)}
			}
		}
	}
	return []string{}
}

func contextText(context map[string]any, key string) string {
	value, ok := context[key]
	if !ok {
		return ""
	}
	return anyText(value)
}

func anyText(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case []any:
		items := make([]string, 0, len(typed))
		for _, item := range typed {
			if text := anyText(item); text != "" {
				items = append(items, text)
			}
		}
		return strings.Join(items, "、")
	case map[string]any:
		return firstText(anyText(typed["title"]), anyText(typed["name"]), anyText(typed["assetName"]), anyText(typed["description"]))
	default:
		return ""
	}
}

func numericContext(context map[string]any, key string) float64 {
	switch typed := context[key].(type) {
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	case float64:
		return typed
	case float32:
		return float64(typed)
	default:
		return 0
	}
}

func firstText(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func taskDisplayName(task domain.DiagnosisTask) string {
	if strings.TrimSpace(task.AssetName) != "" {
		return task.AssetName
	}
	return task.Title
}

func buildReportText(report domain.DiagnosisSummary) string {
	parts := make([]string, 0, len(report.Steps))
	for _, step := range report.Steps {
		parts = append(parts, step.Title+"："+step.Content)
	}
	return strings.Join(parts, "\n")
}

var thinkBlockPattern = regexp.MustCompile(`(?is)<think>.*?</think>`)

func cleanDiagnosisReport(report domain.DiagnosisSummary) domain.DiagnosisSummary {
	for index := range report.Steps {
		report.Steps[index].Content = strings.TrimSpace(thinkBlockPattern.ReplaceAllString(report.Steps[index].Content, ""))
	}
	report.GeneratedReport = strings.TrimSpace(thinkBlockPattern.ReplaceAllString(report.GeneratedReport, ""))
	return report
}
