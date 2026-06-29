package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"aiops-cmdb/services/api-go/internal/domain"
)

func (r *Router) aliyunDiagnosisContext(c *gin.Context) {
	account, secret, err := r.aliyunAccount(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "aliyun account is not saved"})
		return
	}

	client := newAliyunClient(account.AccessKeyID, secret, account.DefaultRegion)
	rules, events, errors := client.describeAlarms(c.Request.Context())

	resources := []domain.CloudResource{}
	if r.resourceStore != nil {
		if items, err := r.resourceStore.CloudResourcesByAccount(c.Request.Context(), account); err != nil {
			errors = append(errors, "resources: "+err.Error())
		} else {
			resources = items
		}
	}

	result := buildAliyunDiagnosisContext(account, rules, events, resources, errors)
	c.JSON(http.StatusOK, result)
}

func buildAliyunDiagnosisContext(account domain.CloudAccount, rules []domain.CloudAlarmRule, events []domain.CloudAlarmEvent, resources []domain.CloudResource, errors []string) domain.CloudDiagnosisContextResult {
	publicAccount := account
	publicAccount.AccessKeyID = ""
	signals := make([]domain.CloudDiagnosisSignal, 0)
	for _, event := range events {
		title := firstNonEmpty(event.Name, event.MetricName, "阿里云告警事件")
		assetID, assetName := matchCloudResource(event.Resource, event.Name, resources)
		signals = append(signals, domain.CloudDiagnosisSignal{
			ID:          firstNonEmpty(event.ID, "event-"+shortTextHash(title+event.TriggeredAt)),
			Kind:        "alarm_event",
			Severity:    normalizeSignalSeverity(event.Level),
			Title:       title,
			AssetID:     assetID,
			AssetName:   firstNonEmpty(assetName, event.Resource),
			Description: eventDescription(event),
			Evidence:    compactStrings([]string{event.Namespace, event.MetricName, event.Status, event.TriggeredAt}),
			Raw:         event.Raw,
		})
	}

	for _, resource := range resources {
		if cloudResourceLooksHealthy(resource) {
			continue
		}
		signals = append(signals, domain.CloudDiagnosisSignal{
			ID:          "resource-" + shortTextHash(resource.ResourceType+resource.ResourceID),
			Kind:        "resource_state",
			Severity:    resourceSignalSeverity(resource),
			Title:       fmt.Sprintf("%s 状态为 %s", firstNonEmpty(resource.Name, resource.ResourceID), firstNonEmpty(resource.RawStatus, "unknown")),
			AssetID:     resource.ResourceID,
			AssetName:   firstNonEmpty(resource.Name, resource.ResourceID),
			Description: fmt.Sprintf("%s/%s 当前状态不是正常运行态，可作为诊断上下文。", resource.ResourceType, resource.Region),
			Evidence:    compactStrings([]string{resource.Provider, resource.ResourceType, resource.Region, resource.RawStatus}),
			Raw:         resource.Raw,
		})
	}

	if len(signals) == 0 && len(rules) > 0 {
		for _, rule := range rules {
			if len(signals) >= 10 {
				break
			}
			signals = append(signals, domain.CloudDiagnosisSignal{
				ID:          firstNonEmpty(rule.ID, "rule-"+shortTextHash(rule.Name+rule.MetricName)),
				Kind:        "alarm_rule",
				Severity:    normalizeSignalSeverity(rule.Level),
				Title:       firstNonEmpty(rule.Name, rule.MetricName, "阿里云监控规则"),
				AssetName:   rule.Resource,
				Description: "当前没有近 24 小时告警事件，保留启用的监控规则作为巡检上下文。",
				Evidence:    compactStrings([]string{rule.Namespace, rule.MetricName, rule.Status, enabledText(rule.Enabled)}),
				Raw:         rule.Raw,
			})
		}
	}

	draft := buildDiagnosisTaskDraft(account, signals, rules, events, resources)
	return domain.CloudDiagnosisContextResult{
		Account:     publicAccount,
		CollectedAt: time.Now().Format(time.RFC3339),
		Summary: domain.CloudDiagnosisSummary{
			RuleCount:     len(rules),
			EventCount:    len(events),
			ResourceCount: len(resources),
			SignalCount:   len(signals),
		},
		Signals:            signals,
		Rules:              rules,
		Events:             events,
		Resources:          resources,
		DiagnosisTaskDraft: draft,
		Errors:             errors,
	}
}

func buildDiagnosisTaskDraft(account domain.CloudAccount, signals []domain.CloudDiagnosisSignal, rules []domain.CloudAlarmRule, events []domain.CloudAlarmEvent, resources []domain.CloudResource) domain.DiagnosisTaskCreateRequest {
	title := "阿里云聚合诊断：" + account.Name
	severity := "P2"
	assetID := ""
	assetName := account.Name
	alertContent := "未发现明确告警事件，基于云监控规则和资产状态做巡检聚合。"
	if len(signals) > 0 {
		title = signals[0].Title
		severity = signals[0].Severity
		assetID = signals[0].AssetID
		assetName = firstNonEmpty(signals[0].AssetName, account.Name)
		alertContent = signals[0].Description
	}
	return domain.DiagnosisTaskCreateRequest{
		Title:        title,
		Source:       "aliyun_context",
		Severity:     severity,
		Priority:     severity,
		AssetID:      assetID,
		AssetName:    assetName,
		AlertContent: alertContent,
		Context: map[string]any{
			"accountId":     account.ID,
			"accountName":   account.Name,
			"signalCount":   len(signals),
			"ruleCount":     len(rules),
			"eventCount":    len(events),
			"resourceCount": len(resources),
			"signals":       signals,
		},
	}
}

func eventDescription(event domain.CloudAlarmEvent) string {
	parts := compactStrings([]string{event.Namespace, event.MetricName, event.Resource, event.Status})
	if len(parts) == 0 {
		return "阿里云 CloudMonitor 返回告警事件，需结合资产和指标继续判断。"
	}
	return "阿里云 CloudMonitor 告警事件：" + strings.Join(parts, " / ")
}

func matchCloudResource(resourceText string, name string, resources []domain.CloudResource) (string, string) {
	haystack := strings.ToLower(resourceText + " " + name)
	for _, resource := range resources {
		candidates := []string{resource.ResourceID, resource.Name}
		for _, candidate := range candidates {
			candidate = strings.ToLower(strings.TrimSpace(candidate))
			if candidate != "" && strings.Contains(haystack, candidate) {
				return resource.ResourceID, resource.Name
			}
		}
	}
	return "", ""
}

func cloudResourceLooksHealthy(resource domain.CloudResource) bool {
	status := strings.ToLower(strings.TrimSpace(resource.RawStatus))
	switch strings.ToUpper(strings.TrimSpace(resource.ResourceType)) {
	case "ECS":
		return status == "running"
	case "RDS":
		return status == "running" || status == "available"
	case "DNS_DOMAIN":
		return status == "managed" || status == "enable" || status == "enabled"
	case "DNS_RECORD":
		return status == "enable" || status == "enabled"
	default:
		return status == "running" || status == "available" || status == "active" || status == "managed" || status == "enable" || status == "enabled"
	}
}

func resourceSignalSeverity(resource domain.CloudResource) string {
	status := strings.ToLower(strings.TrimSpace(resource.RawStatus))
	if status == "stopped" || status == "deleted" || status == "disable" || status == "disabled" {
		return "P2"
	}
	return "P3"
}

func normalizeSignalSeverity(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "P0", "CRITICAL":
		return "P0"
	case "P1", "WARN", "WARNING", "HIGH":
		return "P1"
	case "P3", "INFO", "INFORMATION":
		return "P3"
	default:
		return "P2"
	}
}

func enabledText(enabled bool) string {
	if enabled {
		return "enabled"
	}
	return "disabled"
}

func compactStrings(values []string) []string {
	items := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && value != "-" {
			items = append(items, value)
		}
	}
	return items
}

func shortTextHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])[:12]
}
