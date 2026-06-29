package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"aiops-cmdb/services/api-go/internal/domain"
)

type aliyunClient struct {
	accessKeyID     string
	accessKeySecret string
	region          string
	httpClient      *http.Client
}

func newAliyunClient(accessKeyID string, accessKeySecret string, region string) *aliyunClient {
	return &aliyunClient{
		accessKeyID:     accessKeyID,
		accessKeySecret: accessKeySecret,
		region:          region,
		httpClient:      &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *aliyunClient) test(ctx context.Context) error {
	_, err := c.rpc(ctx, "https://ecs.aliyuncs.com/", map[string]string{
		"Action":  "DescribeRegions",
		"Version": "2014-05-26",
	})
	return err
}

func (c *aliyunClient) syncAssets(ctx context.Context) ([]domain.CloudResource, []domain.CloudResource, []domain.CloudResource, error) {
	regions, err := c.describeRegions(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	ecs := make([]domain.CloudResource, 0)
	rds := make([]domain.CloudResource, 0)
	dns := make([]domain.CloudResource, 0)
	failed := make([]string, 0)
	successfulRegions := 0
	for _, region := range regions {
		ecsItems, err := c.describeECS(ctx, region)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s ECS: %s", region, err.Error()))
		} else {
			ecs = append(ecs, ecsItems...)
			successfulRegions++
		}
		rdsItems, err := c.describeRDS(ctx, region)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s RDS: %s", region, err.Error()))
		} else {
			rds = append(rds, rdsItems...)
			successfulRegions++
		}
	}
	if successfulRegions == 0 && len(failed) > 0 {
		return nil, nil, nil, fmt.Errorf("aliyun sync failed: %s", strings.Join(limitStrings(failed, 3), "; "))
	}
	dnsItems, err := c.describeDNS(ctx)
	if err != nil {
		failed = append(failed, "DNS: "+err.Error())
	} else {
		dns = append(dns, dnsItems...)
	}
	return ecs, rds, dns, nil
}

func (c *aliyunClient) describeAlarms(ctx context.Context) ([]domain.CloudAlarmRule, []domain.CloudAlarmEvent, []string) {
	errors := make([]string, 0)
	rules, err := c.describeAlarmRules(ctx)
	if err != nil {
		errors = append(errors, "rules: "+err.Error())
	}
	events, err := c.describeAlarmEvents(ctx)
	if err != nil {
		errors = append(errors, "events: "+err.Error())
	}
	return rules, events, errors
}

func (c *aliyunClient) describeAlarmRules(ctx context.Context) ([]domain.CloudAlarmRule, error) {
	body, err := c.rpc(ctx, "https://metrics.aliyuncs.com/", map[string]string{
		"Action":     "DescribeMetricRuleList",
		"Version":    "2019-01-01",
		"PageSize":   "100",
		"PageNumber": "1",
	})
	if err != nil {
		return nil, err
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	rawRules := firstMapSlice(
		mapSliceAt(payload, "Alarms", "Alarm"),
		mapSliceAt(payload, "Resources", "Resource"),
		mapSliceAt(payload, "MetricRules", "MetricRule"),
	)
	rules := make([]domain.CloudAlarmRule, 0, len(rawRules))
	for _, raw := range rawRules {
		rules = append(rules, domain.CloudAlarmRule{
			ID:         firstAnyString(raw, "RuleId", "Id", "AlertId"),
			Name:       firstAnyString(raw, "RuleName", "Name", "AlertName"),
			Namespace:  firstAnyString(raw, "Namespace", "NameSpace"),
			MetricName: firstAnyString(raw, "MetricName", "Metric"),
			Resource:   firstAnyString(raw, "Resources", "Dimensions", "Resource"),
			Level:      firstAnyString(raw, "Level", "Severity"),
			Status:     firstAnyString(raw, "AlertState", "State", "Status"),
			Enabled:    anyBool(raw, "EnableState", "Enable", "Enabled"),
			Raw:        raw,
		})
	}
	return rules, nil
}

func (c *aliyunClient) describeAlarmEvents(ctx context.Context) ([]domain.CloudAlarmEvent, error) {
	end := time.Now()
	start := end.Add(-24 * time.Hour)
	body, err := c.rpc(ctx, "https://metrics.aliyuncs.com/", map[string]string{
		"Action":    "DescribeAlertLogList",
		"Version":   "2019-01-01",
		"PageSize":  "100",
		"StartTime": fmt.Sprintf("%d", start.UnixMilli()),
		"EndTime":   fmt.Sprintf("%d", end.UnixMilli()),
	})
	if err != nil {
		return nil, err
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	rawEvents := firstMapSlice(
		mapSliceAt(payload, "AlertLogList", "AlertLog"),
		mapSliceAt(payload, "AlertLogList"),
		mapSliceAt(payload, "AlarmHistoryList", "AlarmHistory"),
		mapSliceAt(payload, "AlarmHistoryList"),
	)
	events := make([]domain.CloudAlarmEvent, 0, len(rawEvents))
	for _, raw := range rawEvents {
		events = append(events, domain.CloudAlarmEvent{
			ID:          firstAnyString(raw, "AlertId", "Id", "RuleId"),
			Name:        firstAnyString(raw, "AlertName", "RuleName", "Name"),
			Namespace:   firstAnyString(raw, "Namespace", "NameSpace"),
			MetricName:  firstAnyString(raw, "MetricName", "Metric"),
			Resource:    firstAnyString(raw, "Resources", "Dimensions", "Resource"),
			Level:       firstAnyString(raw, "Level", "Severity"),
			Status:      firstAnyString(raw, "Status", "State", "AlertState"),
			TriggeredAt: firstAnyString(raw, "Time", "Timestamp", "LastTime", "AlertTime"),
			Raw:         raw,
		})
	}
	return events, nil
}

func (c *aliyunClient) describeRegions(ctx context.Context) ([]string, error) {
	body, err := c.rpc(ctx, "https://ecs.aliyuncs.com/", map[string]string{
		"Action":  "DescribeRegions",
		"Version": "2014-05-26",
	})
	if err != nil {
		return nil, err
	}
	var payload struct {
		Regions struct {
			Region []struct {
				RegionID string `json:"RegionId"`
			} `json:"Region"`
		} `json:"Regions"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	regions := make([]string, 0, len(payload.Regions.Region))
	for _, region := range payload.Regions.Region {
		if region.RegionID != "" {
			regions = append(regions, region.RegionID)
		}
	}
	if len(regions) == 0 {
		return nil, fmt.Errorf("aliyun api returned no regions")
	}
	return regions, nil
}

func (c *aliyunClient) describeECS(ctx context.Context, region string) ([]domain.CloudResource, error) {
	body, err := c.rpc(ctx, "https://ecs.aliyuncs.com/", map[string]string{
		"Action":   "DescribeInstances",
		"Version":  "2014-05-26",
		"RegionId": region,
		"PageSize": "50",
	})
	if err != nil {
		return nil, err
	}
	var payload struct {
		Instances struct {
			Instance []struct {
				InstanceID   string `json:"InstanceId"`
				InstanceName string `json:"InstanceName"`
				RegionID     string `json:"RegionId"`
				Status       string `json:"Status"`
				PublicIP     struct {
					IPAddress []string `json:"IpAddress"`
				} `json:"PublicIpAddress"`
				VpcAttributes struct {
					PrivateIPAddress struct {
						IPAddress []string `json:"IpAddress"`
					} `json:"PrivateIpAddress"`
				} `json:"VpcAttributes"`
			} `json:"Instance"`
		} `json:"Instances"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	items := make([]domain.CloudResource, 0)
	for _, instance := range payload.Instances.Instance {
		name := firstNonEmpty(instance.InstanceName, instance.InstanceID)
		items = append(items, domain.CloudResource{
			Provider:     "aliyun",
			ResourceType: "ECS",
			ResourceID:   instance.InstanceID,
			Name:         name,
			Region:       firstNonEmpty(instance.RegionID, region),
			RawStatus:    instance.Status,
			IP:           firstIP(instance.VpcAttributes.PrivateIPAddress.IPAddress, instance.PublicIP.IPAddress),
			Raw:          structToMap(instance),
		})
	}
	return items, nil
}

func (c *aliyunClient) describeRDS(ctx context.Context, region string) ([]domain.CloudResource, error) {
	body, err := c.rpc(ctx, "https://rds.aliyuncs.com/", map[string]string{
		"Action":   "DescribeDBInstances",
		"Version":  "2014-08-15",
		"RegionId": region,
		"PageSize": "50",
	})
	if err != nil {
		return nil, err
	}
	var payload struct {
		Items struct {
			DBInstance []struct {
				DBInstanceID          string `json:"DBInstanceId"`
				DBInstanceDescription string `json:"DBInstanceDescription"`
				RegionID              string `json:"RegionId"`
				DBInstanceStatus      string `json:"DBInstanceStatus"`
				ConnectionString      string `json:"ConnectionString"`
			} `json:"DBInstance"`
		} `json:"Items"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	items := make([]domain.CloudResource, 0)
	for _, instance := range payload.Items.DBInstance {
		name := firstNonEmpty(instance.DBInstanceDescription, instance.DBInstanceID)
		items = append(items, domain.CloudResource{
			Provider:     "aliyun",
			ResourceType: "RDS",
			ResourceID:   instance.DBInstanceID,
			Name:         name,
			Region:       firstNonEmpty(instance.RegionID, region),
			RawStatus:    instance.DBInstanceStatus,
			IP:           instance.ConnectionString,
			Raw:          structToMap(instance),
		})
	}
	return items, nil
}

func (c *aliyunClient) describeDNS(ctx context.Context) ([]domain.CloudResource, error) {
	body, err := c.rpc(ctx, "https://alidns.aliyuncs.com/", map[string]string{
		"Action":   "DescribeDomains",
		"Version":  "2015-01-09",
		"PageSize": "100",
	})
	if err != nil {
		return nil, err
	}
	var payload struct {
		Domains struct {
			Domain []struct {
				DomainID        string `json:"DomainId"`
				DomainName      string `json:"DomainName"`
				AliDomain       bool   `json:"AliDomain"`
				InstanceID      string `json:"InstanceId"`
				VersionCode     string `json:"VersionCode"`
				PunyCode        string `json:"PunyCode"`
				ResourceGroupID string `json:"ResourceGroupId"`
			} `json:"Domain"`
		} `json:"Domains"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	items := make([]domain.CloudResource, 0)
	for _, dnsDomain := range payload.Domains.Domain {
		raw := structToMap(dnsDomain)
		resourceID := firstNonEmpty(dnsDomain.DomainID, dnsDomain.DomainName)
		items = append(items, domain.CloudResource{
			Provider:     "aliyun",
			ResourceType: "DNS_DOMAIN",
			ResourceID:   resourceID,
			Name:         dnsDomain.DomainName,
			Region:       "global",
			RawStatus:    "Managed",
			IP:           "-",
			Raw:          raw,
		})
		records, err := c.describeDNSRecords(ctx, dnsDomain.DomainName)
		if err != nil {
			continue
		}
		items = append(items, records...)
	}
	return items, nil
}

func (c *aliyunClient) describeDNSRecords(ctx context.Context, domainName string) ([]domain.CloudResource, error) {
	body, err := c.rpc(ctx, "https://alidns.aliyuncs.com/", map[string]string{
		"Action":     "DescribeDomainRecords",
		"Version":    "2015-01-09",
		"DomainName": domainName,
		"PageSize":   "100",
	})
	if err != nil {
		return nil, err
	}
	var payload struct {
		DomainRecords struct {
			Record []struct {
				RecordID string `json:"RecordId"`
				RR       string `json:"RR"`
				Type     string `json:"Type"`
				Value    string `json:"Value"`
				Status   string `json:"Status"`
				TTL      int    `json:"TTL"`
				Line     string `json:"Line"`
			} `json:"Record"`
		} `json:"DomainRecords"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	items := make([]domain.CloudResource, 0, len(payload.DomainRecords.Record))
	for _, record := range payload.DomainRecords.Record {
		name := record.RR + "." + domainName
		if record.RR == "@" {
			name = domainName
		}
		raw := structToMap(record)
		raw["DomainName"] = domainName
		items = append(items, domain.CloudResource{
			Provider:     "aliyun",
			ResourceType: "DNS_RECORD",
			ResourceID:   firstNonEmpty(record.RecordID, domainName+":"+record.RR+":"+record.Type),
			Name:         name,
			Region:       "global",
			RawStatus:    firstNonEmpty(record.Status, "unknown"),
			IP:           record.Value,
			Raw:          raw,
		})
	}
	return items, nil
}

func (c *aliyunClient) rpc(ctx context.Context, endpoint string, action map[string]string) ([]byte, error) {
	values := map[string]string{
		"AccessKeyId":      c.accessKeyID,
		"Format":           "JSON",
		"SignatureMethod":  "HMAC-SHA1",
		"SignatureNonce":   fmt.Sprintf("%d", time.Now().UnixNano()),
		"SignatureVersion": "1.0",
		"Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	}
	for key, value := range action {
		values[key] = value
	}
	values["Signature"] = c.sign(values)

	query := url.Values{}
	for key, value := range values {
		query.Set(key, value)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("aliyun api %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func (c *aliyunClient) sign(values map[string]string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, percentEncode(key)+"="+percentEncode(values[key]))
	}
	stringToSign := "GET&%2F&" + percentEncode(strings.Join(pairs, "&"))
	mac := hmac.New(sha1.New, []byte(c.accessKeySecret+"&"))
	mac.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func percentEncode(value string) string {
	encoded := url.QueryEscape(value)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	encoded = strings.ReplaceAll(encoded, "*", "%2A")
	encoded = strings.ReplaceAll(encoded, "%7E", "~")
	return encoded
}

func firstIP(groups ...[]string) string {
	for _, group := range groups {
		for _, item := range group {
			if item != "" {
				return item
			}
		}
	}
	return "-"
}

func limitStrings(items []string, max int) []string {
	if len(items) <= max {
		return items
	}
	return items[:max]
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return "-"
}

func structToMap(value any) map[string]any {
	data, err := json.Marshal(value)
	if err != nil {
		return map[string]any{}
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return map[string]any{}
	}
	return result
}

func firstMapSlice(groups ...[]map[string]any) []map[string]any {
	for _, group := range groups {
		if len(group) > 0 {
			return group
		}
	}
	return []map[string]any{}
}

func mapSliceAt(raw map[string]any, path ...string) []map[string]any {
	var current any = raw
	for _, key := range path {
		object, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = object[key]
	}
	switch typed := current.(type) {
	case []any:
		items := make([]map[string]any, 0, len(typed))
		for _, item := range typed {
			if object, ok := item.(map[string]any); ok {
				items = append(items, object)
			}
		}
		return items
	case map[string]any:
		return []map[string]any{typed}
	default:
		return nil
	}
}

func firstAnyString(raw map[string]any, keys ...string) string {
	for _, key := range keys {
		value, ok := raw[key]
		if !ok || value == nil {
			continue
		}
		switch typed := value.(type) {
		case string:
			if strings.TrimSpace(typed) != "" {
				return typed
			}
		case float64:
			return fmt.Sprintf("%.0f", typed)
		case bool:
			if typed {
				return "true"
			}
			return "false"
		default:
			data, err := json.Marshal(typed)
			if err == nil && string(data) != "null" {
				return string(data)
			}
		}
	}
	return ""
}

func anyBool(raw map[string]any, keys ...string) bool {
	for _, key := range keys {
		value, ok := raw[key]
		if !ok {
			continue
		}
		switch typed := value.(type) {
		case bool:
			return typed
		case string:
			normalized := strings.ToLower(strings.TrimSpace(typed))
			return normalized == "true" || normalized == "1" || normalized == "enable" || normalized == "enabled"
		case float64:
			return typed != 0
		}
	}
	return false
}

func cloudStatus(status string) string {
	switch strings.ToLower(status) {
	case "running", "available":
		return "healthy"
	default:
		return "warning"
	}
}
