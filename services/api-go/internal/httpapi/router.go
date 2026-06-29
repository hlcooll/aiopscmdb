package httpapi

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"aiops-cmdb/services/api-go/internal/ai"
	"aiops-cmdb/services/api-go/internal/config"
	"aiops-cmdb/services/api-go/internal/domain"
	"aiops-cmdb/services/api-go/internal/store"
)

type Router struct {
	cfg           config.Config
	store         *store.MemoryStore
	aiClient      *ai.Client
	modelStore    *store.ModelSettingsStore
	cloudStore    *store.CloudAccountStore
	resourceStore *store.CloudResourceStore
	localStore    *store.LocalAssetStore
	taskStore     *store.DiagnosisTaskStore
	taskQueue     diagnosisTaskQueue
}

type diagnosisTaskQueue interface {
	EnqueueDiagnosisTask(ctx context.Context, taskID string) error
}

func NewRouter(cfg config.Config, repo *store.MemoryStore, aiClient *ai.Client, modelStore *store.ModelSettingsStore, cloudStore *store.CloudAccountStore, resourceStore *store.CloudResourceStore, localStore *store.LocalAssetStore, taskStore *store.DiagnosisTaskStore, taskQueue diagnosisTaskQueue) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := &Router{cfg: cfg, store: repo, aiClient: aiClient, modelStore: modelStore, cloudStore: cloudStore, resourceStore: resourceStore, localStore: localStore, taskStore: taskStore, taskQueue: taskQueue}
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(requestHeaders())
	engine.Use(cors())

	engine.GET("/healthz", r.health)

	api := engine.Group("/api")
	api.GET("/dashboard", r.dashboard)
	api.GET("/assets", r.assets)
	api.POST("/assets/folders", r.createAssetFolder)
	api.GET("/cloud/aliyun/accounts", r.listAliyunAccounts)
	api.POST("/cloud/aliyun/accounts", r.saveAliyunAccount)
	api.POST("/cloud/aliyun/accounts/from-csv", r.saveAliyunAccountFromCSV)
	api.POST("/cloud/aliyun/accounts/test", r.testAliyunAccount)
	api.POST("/cloud/aliyun/accounts/sync", r.syncAliyunAssets)
	api.PATCH("/cloud/aliyun/accounts/:id", r.renameAliyunAccount)
	api.POST("/cloud/aliyun/accounts/:id/test", r.testAliyunAccountByID)
	api.POST("/cloud/aliyun/accounts/:id/sync", r.syncAliyunAssetsByID)
	api.GET("/cloud/aliyun/accounts/:id/alarms", r.listAliyunAlarms)
	api.GET("/cloud/aliyun/accounts/:id/diagnosis-context", r.aliyunDiagnosisContext)
	api.POST("/local/assets", r.saveLocalAsset)
	api.POST("/local/assets/from-csv", r.importLocalAssetsFromCSV)
	api.POST("/local/assets/discover", r.discoverLocalAssets)
	api.DELETE("/local/assets/:id", r.deleteLocalAsset)
	api.GET("/model-settings/default", r.modelSettings)
	api.PUT("/model-settings/default", r.updateModelSettings)
	api.POST("/model-settings/test", r.modelTest)
	api.POST("/middleware/test", r.middlewareTest)
	api.POST("/alerts/:id/diagnose", r.diagnoseAlert)
	api.GET("/diagnosis/tasks", r.listDiagnosisTasks)
	api.POST("/diagnosis/tasks", r.createDiagnosisTask)
	api.GET("/diagnosis/tasks/:id", r.getDiagnosisTask)
	api.DELETE("/diagnosis/tasks/:id", r.deleteDiagnosisTask)
	api.POST("/diagnosis/tasks/:id/start", r.startDiagnosisTask)
	api.POST("/diagnosis/tasks/:id/messages", r.chatDiagnosisTask)
	api.POST("/ai/chat", r.aiChat)

	return engine
}

func requestHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Next()
	}
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
		}
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, Idempotency-Key")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func (r *Router) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "api-go",
	})
}

func (r *Router) dashboard(c *gin.Context) {
	base := r.store.Dashboard()
	accounts, _ := r.aliyunAccounts(c.Request.Context())
	localAssets, _ := r.localAssets(c.Request.Context())
	cloudAssets, _ := r.cloudAssets(c.Request.Context())
	assets := append([]domain.AssetInventoryItem{}, cloudAssets...)
	assets = append(assets, localAssets...)
	tasks := []domain.DiagnosisTask{}
	if r.taskStore != nil {
		tasks, _ = r.taskStore.List(c.Request.Context())
	}
	c.JSON(http.StatusOK, buildLiveDashboard(base.Overview.Model, accounts, assets, tasks))
}

func (r *Router) assets(c *gin.Context) {
	accounts, err := r.aliyunAccounts(c.Request.Context())
	if err != nil {
		accounts = []domain.CloudAccount{}
	}
	localAssets, err := r.localAssets(c.Request.Context())
	if err != nil {
		localAssets = []domain.AssetInventoryItem{}
	}
	cloudAssets, err := r.cloudAssets(c.Request.Context())
	if err != nil {
		cloudAssets = []domain.AssetInventoryItem{}
	}
	c.JSON(http.StatusOK, r.store.AssetInventoryWithExternal(accounts, localAssets, cloudAssets))
}

func (r *Router) createAssetFolder(c *gin.Context) {
	var req domain.AssetFolderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid asset folder payload"})
		return
	}
	inventory, err := r.store.AddAssetFolder(req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "parent folder not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, inventory)
}

func (r *Router) saveAliyunAccount(c *gin.Context) {
	var req domain.CloudAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid aliyun account payload"})
		return
	}
	account, err := r.saveAliyun(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	accounts, _ := r.aliyunAccounts(c.Request.Context())
	c.JSON(http.StatusCreated, domain.CloudActionResult{Account: account, Accounts: accounts, Message: "阿里云账号已保存"})
}

func (r *Router) saveAliyunAccountFromCSV(c *gin.Context) {
	file, err := openAccessKeyCSV()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "AccessKey.csv not found"})
		return
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil || len(rows) < 2 || len(rows[1]) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid AccessKey.csv"})
		return
	}
	account, err := r.saveAliyun(c.Request.Context(), domain.CloudAccountRequest{
		Name:            "AccessKey.csv",
		AccessKeyID:     rows[1][0],
		AccessKeySecret: rows[1][1],
		DefaultRegion:   "all-regions",
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	accounts, _ := r.aliyunAccounts(c.Request.Context())
	c.JSON(http.StatusCreated, domain.CloudActionResult{Account: account, Accounts: accounts, Message: "已从 AccessKey.csv 保存阿里云账号"})
}

func (r *Router) renameAliyunAccount(c *gin.Context) {
	var req domain.CloudAccountRenameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid aliyun account rename payload"})
		return
	}
	account, err := r.renameAliyun(c.Request.Context(), c.Param("id"), req.Name)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "aliyun account not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	accounts, _ := r.aliyunAccounts(c.Request.Context())
	c.JSON(http.StatusOK, domain.CloudActionResult{Account: account, Accounts: accounts, Message: "阿里云账号名称已更新"})
}

func openAccessKeyCSV() (*os.File, error) {
	paths := []string{
		"AccessKey.csv",
		"../../AccessKey.csv",
		"/Volumes/ssd/codex/cmdb/AccessKey.csv",
	}
	var lastErr error
	for _, path := range paths {
		file, err := os.Open(path)
		if err == nil {
			return file, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

func (r *Router) testAliyunAccount(c *gin.Context) {
	account, secret, err := r.firstAliyunAccount(c.Request.Context())
	r.testAliyun(c, account, secret, err)
}

func (r *Router) testAliyunAccountByID(c *gin.Context) {
	account, secret, err := r.aliyunAccount(c.Request.Context(), c.Param("id"))
	r.testAliyun(c, account, secret, err)
}

func (r *Router) testAliyun(c *gin.Context, account domain.CloudAccount, secret string, err error) {
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "aliyun account is not saved"})
		return
	}
	err = newAliyunClient(account.AccessKeyID, secret, account.DefaultRegion).test(c.Request.Context())
	status := "connected"
	message := "AK/SK 测试通过"
	if err != nil {
		status = "failed"
		message = err.Error()
	}
	updated, updateErr := r.updateAliyunStatus(c.Request.Context(), account.ID, status)
	if updateErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": updateErr.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadGateway, domain.CloudActionResult{Account: updated, Message: message})
		return
	}
	c.JSON(http.StatusOK, domain.CloudActionResult{Account: updated, Message: message})
}

func (r *Router) syncAliyunAssets(c *gin.Context) {
	account, secret, err := r.firstAliyunAccount(c.Request.Context())
	r.syncAliyun(c, account, secret, err)
}

func (r *Router) syncAliyunAssetsByID(c *gin.Context) {
	account, secret, err := r.aliyunAccount(c.Request.Context(), c.Param("id"))
	r.syncAliyun(c, account, secret, err)
}

func (r *Router) syncAliyun(c *gin.Context, account domain.CloudAccount, secret string, err error) {
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "aliyun account is not saved"})
		return
	}
	ecs, rds, dns, err := newAliyunClient(account.AccessKeyID, secret, account.DefaultRegion).syncAssets(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	resources := append(ecs, rds...)
	resources = append(resources, dns...)
	if r.resourceStore != nil {
		if _, err := r.resourceStore.SaveCloudResources(c.Request.Context(), account, resources); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
	}
	summary := "全 Region 同步：ECS " + strconv.Itoa(len(ecs)) + " / RDS " + strconv.Itoa(len(rds)) + " / DNS " + strconv.Itoa(len(dns))
	updated, updateErr := r.updateAliyunSyncResult(c.Request.Context(), account.ID, summary)
	if updateErr != nil {
		updated = account
		updated.Status = "synced"
		updated.LastSyncAt = "刚刚"
		updated.LastSyncSummary = summary
	}
	accounts, _ := r.aliyunAccounts(c.Request.Context())
	localAssets, _ := r.localAssets(c.Request.Context())
	cloudAssets, _ := r.cloudAssets(c.Request.Context())
	inventory := r.store.AssetInventoryWithExternal(accounts, localAssets, cloudAssets)
	c.JSON(http.StatusOK, domain.CloudActionResult{
		Account:   updated,
		Accounts:  accounts,
		Inventory: inventory,
		Message:   "阿里云全 Region ECS/RDS 同步完成",
	})
}

func (r *Router) listAliyunAccounts(c *gin.Context) {
	accounts, err := r.aliyunAccounts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"items": []domain.CloudAccount{}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": accounts})
}

func (r *Router) listAliyunAlarms(c *gin.Context) {
	account, secret, err := r.aliyunAccount(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "aliyun account is not saved"})
		return
	}
	rules, events, errors := newAliyunClient(account.AccessKeyID, secret, account.DefaultRegion).describeAlarms(c.Request.Context())
	c.JSON(http.StatusOK, domain.CloudAlarmResult{
		AccountID: account.ID,
		Rules:     rules,
		Events:    events,
		Errors:    errors,
	})
}

func (r *Router) saveLocalAsset(c *gin.Context) {
	var req domain.LocalAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid local asset payload"})
		return
	}
	result, err := r.saveLocalAssets(c.Request.Context(), []domain.LocalAssetRequest{req}, "manual")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (r *Router) importLocalAssetsFromCSV(c *gin.Context) {
	file, err := openLocalAssetsCSV()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "local-assets.csv not found"})
		return
	}
	defer file.Close()

	requests, failed, err := parseLocalAssetCSV(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := r.saveLocalAssets(c.Request.Context(), requests, "csv")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if failed > 0 {
		result.Message += "，跳过 " + strconv.Itoa(failed) + " 行"
	}
	c.JSON(http.StatusCreated, result)
}

func (r *Router) discoverLocalAssets(c *gin.Context) {
	result, err := r.saveLocalAssets(c.Request.Context(), r.discoveredLocalAssets(), "discovery")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (r *Router) deleteLocalAsset(c *gin.Context) {
	if r.localStore == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "database is not configured"})
		return
	}
	if err := r.localStore.DeleteLocalAsset(c.Request.Context(), c.Param("id")); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "local asset not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	accounts, _ := r.aliyunAccounts(c.Request.Context())
	localAssets, _ := r.localAssets(c.Request.Context())
	cloudAssets, _ := r.cloudAssets(c.Request.Context())
	c.JSON(http.StatusOK, domain.LocalAssetActionResult{
		Inventory: r.store.AssetInventoryWithExternal(accounts, localAssets, cloudAssets),
		Message:   "本地资产已删除",
	})
}

func (r *Router) saveLocalAssets(ctx context.Context, requests []domain.LocalAssetRequest, origin string) (domain.LocalAssetActionResult, error) {
	if len(requests) == 0 {
		return domain.LocalAssetActionResult{}, errors.New("no local assets to save")
	}
	if r.localStore == nil {
		return domain.LocalAssetActionResult{}, errors.New("database is not configured")
	}
	results, err := r.localStore.SaveLocalAssets(ctx, requests, origin)
	if err != nil {
		return domain.LocalAssetActionResult{}, err
	}
	created := 0
	updated := 0
	items := make([]domain.AssetInventoryItem, 0, len(results))
	for _, result := range results {
		if result.Created {
			created++
		} else {
			updated++
		}
		items = append(items, result.Item)
	}
	accounts, _ := r.aliyunAccounts(ctx)
	localAssets, _ := r.localAssets(ctx)
	cloudAssets, _ := r.cloudAssets(ctx)
	inventory := r.store.AssetInventoryWithExternal(accounts, localAssets, cloudAssets)
	actionResult := domain.LocalAssetActionResult{
		Items:     items,
		Inventory: inventory,
		Created:   created,
		Updated:   updated,
		Message:   "本地资产已写入 PostgreSQL：新增 " + strconv.Itoa(created) + " / 更新 " + strconv.Itoa(updated),
	}
	if len(items) == 1 {
		actionResult.Item = items[0]
	}
	return actionResult, nil
}

func (r *Router) localAssets(ctx context.Context) ([]domain.AssetInventoryItem, error) {
	if r.localStore == nil {
		return nil, errors.New("database is not configured")
	}
	return r.localStore.LocalAssets(ctx)
}

func (r *Router) cloudAssets(ctx context.Context) ([]domain.AssetInventoryItem, error) {
	if r.resourceStore == nil {
		return nil, errors.New("database is not configured")
	}
	return r.resourceStore.CloudAssets(ctx)
}

func openLocalAssetsCSV() (*os.File, error) {
	paths := []string{
		"local-assets.csv",
		"../../local-assets.csv",
		"/Volumes/ssd/codex/cmdb/local-assets.csv",
	}
	var lastErr error
	for _, path := range paths {
		file, err := os.Open(path)
		if err == nil {
			return file, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

func parseLocalAssetCSV(reader io.Reader) ([]domain.LocalAssetRequest, int, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	rows, err := csvReader.ReadAll()
	if err != nil {
		return nil, 0, err
	}
	if len(rows) < 2 {
		return nil, 0, errors.New("local-assets.csv has no asset rows")
	}
	headers := map[string]int{}
	for index, header := range rows[0] {
		headers[strings.ToLower(strings.TrimSpace(header))] = index
	}
	required := []string{"name"}
	for _, key := range required {
		if _, ok := headers[key]; !ok {
			return nil, 0, errors.New("local-assets.csv missing required column: " + key)
		}
	}
	requests := make([]domain.LocalAssetRequest, 0, len(rows)-1)
	failed := 0
	for _, row := range rows[1:] {
		req := domain.LocalAssetRequest{
			Name:        csvValue(row, headers, "name"),
			Type:        csvValue(row, headers, "type"),
			IP:          csvValue(row, headers, "ip"),
			Region:      csvValue(row, headers, "region"),
			Environment: csvValue(row, headers, "environment"),
			Owner:       csvValue(row, headers, "owner"),
			Status:      csvValue(row, headers, "status"),
		}
		if strings.TrimSpace(req.Name) == "" {
			failed++
			continue
		}
		requests = append(requests, req)
	}
	if len(requests) == 0 {
		return nil, failed, errors.New("local-assets.csv has no valid asset rows")
	}
	return requests, failed, nil
}

func csvValue(row []string, headers map[string]int, key string) string {
	index, ok := headers[key]
	if !ok || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}

func (r *Router) discoveredLocalAssets() []domain.LocalAssetRequest {
	return []domain.LocalAssetRequest{
		{Name: "postgres-appdb", Type: "PostgreSQL", IP: r.cfg.Database.Host, Region: "local", Environment: "prod", Owner: "平台运维", Status: "healthy"},
		{Name: "redis-cache", Type: "Redis", IP: strings.Split(r.cfg.Redis.Addr, ":")[0], Region: "local", Environment: "prod", Owner: "平台运维", Status: "healthy"},
		{Name: "vllm-" + r.cfg.Model.Model, Type: "LLM Service", IP: hostFromURL(r.cfg.Model.BaseURL), Region: "local", Environment: "prod", Owner: "AI 平台", Status: "healthy"},
		{Name: "api-go-service", Type: "Go API", IP: "127.0.0.1", Region: "local", Environment: "dev", Owner: "平台运维", Status: "healthy"},
		{Name: "python-ai-service", Type: "Python AI", IP: hostFromURL(r.cfg.AI.URL), Region: "local", Environment: "dev", Owner: "AI 平台", Status: "healthy"},
	}
}

func hostFromURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Hostname() == "" {
		return rawURL
	}
	return parsed.Hostname()
}

func (r *Router) saveAliyun(ctx context.Context, req domain.CloudAccountRequest) (domain.CloudAccount, error) {
	if r.cloudStore != nil {
		if account, err := r.cloudStore.SaveAliyunAccount(ctx, req); err == nil {
			return account, nil
		}
	}
	return r.store.SaveAliyunAccount(req)
}

func (r *Router) aliyunAccounts(ctx context.Context) ([]domain.CloudAccount, error) {
	if r.cloudStore != nil {
		if accounts, err := r.cloudStore.AliyunAccounts(ctx); err == nil {
			return accounts, nil
		}
	}
	return r.store.AliyunAccounts(), nil
}

func (r *Router) firstAliyunAccount(ctx context.Context) (domain.CloudAccount, string, error) {
	if r.cloudStore != nil {
		accounts, err := r.cloudStore.AliyunAccounts(ctx)
		if err == nil && len(accounts) > 0 {
			return r.cloudStore.AliyunAccount(ctx, accounts[0].ID)
		}
	}
	return r.store.AliyunAccount()
}

func (r *Router) aliyunAccount(ctx context.Context, id string) (domain.CloudAccount, string, error) {
	if r.cloudStore != nil {
		if account, secret, err := r.cloudStore.AliyunAccount(ctx, id); err == nil {
			return account, secret, nil
		}
	}
	return r.store.AliyunAccountByID(id)
}

func (r *Router) renameAliyun(ctx context.Context, id string, name string) (domain.CloudAccount, error) {
	if r.cloudStore != nil {
		if account, err := r.cloudStore.RenameAliyunAccount(ctx, id, name); err == nil {
			return account, nil
		}
	}
	return r.store.RenameAliyunAccountByID(id, name)
}

func (r *Router) updateAliyunStatus(ctx context.Context, id string, status string) (domain.CloudAccount, error) {
	if r.cloudStore != nil {
		if account, err := r.cloudStore.UpdateAliyunAccountStatus(ctx, id, status); err == nil {
			return account, nil
		}
	}
	return r.store.UpdateAliyunAccountStatusByID(id, status)
}

func (r *Router) updateAliyunSyncResult(ctx context.Context, id string, summary string) (domain.CloudAccount, error) {
	if r.cloudStore != nil {
		if account, err := r.cloudStore.UpdateAliyunSyncResult(ctx, id, summary); err == nil {
			return account, nil
		}
	}
	account, _, err := r.store.AliyunAccountByID(id)
	if err != nil {
		return domain.CloudAccount{}, err
	}
	account.Status = "synced"
	account.LastSyncAt = "刚刚"
	account.LastSyncSummary = summary
	return account, nil
}

func (r *Router) overview(c *gin.Context) {
	c.JSON(http.StatusOK, r.store.Overview())
}

func (r *Router) graph(c *gin.Context) {
	c.JSON(http.StatusOK, r.store.Graph())
}

func (r *Router) alerts(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": r.store.Alerts()})
}

func (r *Router) assetImports(c *gin.Context) {
	c.JSON(http.StatusOK, r.store.AssetImportCenter())
}

func (r *Router) importAssetsCSV(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing csv file"})
		return
	}
	defer file.Close()

	assets, failed, err := parseAssetCSV(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(assets) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no valid asset rows found"})
		return
	}

	result := r.store.ImportAssets(header.Filename, assets, failed)
	c.JSON(http.StatusCreated, result)
}

func (r *Router) syncAssetSource(c *gin.Context) {
	var req domain.AssetSourceSyncRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.SourceID) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "sourceId is required"})
		return
	}

	result, err := r.store.SyncAssetSource(req.SourceID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "source not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sync source"})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (r *Router) diagnosis(c *gin.Context) {
	c.JSON(http.StatusOK, r.store.Diagnosis())
}

func (r *Router) modelSettings(c *gin.Context) {
	if r.modelStore != nil {
		model, err := r.modelStore.Default(c.Request.Context())
		if err == nil {
			r.store.SetModelStatus(model)
			c.JSON(http.StatusOK, model)
			return
		}
	}
	c.JSON(http.StatusOK, r.store.ModelStatus())
}

func (r *Router) updateModelSettings(c *gin.Context) {
	var req domain.ModelSettingsUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid model settings payload"})
		return
	}
	req.Provider = strings.TrimSpace(req.Provider)
	req.Name = strings.TrimSpace(req.Name)
	req.Model = strings.TrimSpace(req.Model)
	req.BaseURL = strings.TrimSpace(req.BaseURL)
	if req.Provider == "" || req.Name == "" || req.Model == "" || req.BaseURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provider, name, model and baseUrl are required"})
		return
	}
	if req.TimeoutSeconds <= 0 {
		req.TimeoutSeconds = 120
	}

	if r.modelStore == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database is not configured"})
		return
	}
	model, err := r.modelStore.SaveDefault(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	r.store.SetModelStatus(model)
	c.JSON(http.StatusOK, model)
}

func (r *Router) modelTest(c *gin.Context) {
	online := r.aiClient.Health(c.Request.Context())
	status := "offline"
	if online {
		status = "online"
	}
	c.JSON(http.StatusOK, gin.H{
		"provider": "python-ai-service",
		"status":   status,
		"online":   online,
	})
}

func (r *Router) middlewareTest(c *gin.Context) {
	c.JSON(http.StatusOK, testMiddleware(c.Request.Context(), r.cfg))
}

func (r *Router) diagnoseAlert(c *gin.Context) {
	alert, err := r.store.AlertByID(c.Param("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "alert not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load alert"})
		return
	}

	fallback := r.store.Diagnosis()
	diagnosis, err := r.aiClient.Diagnose(c.Request.Context(), alert, fallback)
	if err != nil {
		diagnosis = fallback
	}

	response := domain.DiagnoseResponse{
		TaskID:    "task-" + alert.ID,
		AlertID:   alert.ID,
		Status:    "succeeded",
		Diagnosis: diagnosis,
	}
	c.JSON(http.StatusOK, response)
}

func (r *Router) listDiagnosisTasks(c *gin.Context) {
	if r.taskStore == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "diagnosis task store is not configured"})
		return
	}
	tasks, err := r.taskStore.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, domain.DiagnosisTaskListResult{Items: tasks})
}

func (r *Router) createDiagnosisTask(c *gin.Context) {
	if r.taskStore == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "diagnosis task store is not configured"})
		return
	}
	var req domain.DiagnosisTaskCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid diagnosis task payload"})
		return
	}
	task, err := r.taskStore.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, domain.DiagnosisTaskActionResult{Task: task, Message: "诊断任务已创建"})
}

func (r *Router) getDiagnosisTask(c *gin.Context) {
	if r.taskStore == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "diagnosis task store is not configured"})
		return
	}
	task, err := r.taskStore.Task(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "diagnosis task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

func (r *Router) deleteDiagnosisTask(c *gin.Context) {
	if r.taskStore == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "diagnosis task store is not configured"})
		return
	}
	if err := r.taskStore.Delete(c.Request.Context(), c.Param("id")); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "diagnosis task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (r *Router) startDiagnosisTask(c *gin.Context) {
	if r.taskStore == nil || r.taskQueue == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "diagnosis queue is not configured"})
		return
	}
	task, err := r.taskStore.MarkQueued(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "diagnosis task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := r.taskQueue.EnqueueDiagnosisTask(c.Request.Context(), task.ID); err != nil {
		_, _ = r.taskStore.Fail(c.Request.Context(), task.ID, err.Error())
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, domain.DiagnosisTaskActionResult{Task: task, Message: "任务已写入 Redis Stream，等待 worker 消费"})
}

func (r *Router) chatDiagnosisTask(c *gin.Context) {
	if r.taskStore == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "diagnosis task store is not configured"})
		return
	}
	task, err := r.taskStore.Task(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "diagnosis task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var req domain.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat payload"})
		return
	}
	if len(req.Messages) == 0 || strings.TrimSpace(req.Messages[len(req.Messages)-1].Content) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
		return
	}
	req.Context = map[string]any{
		"task":    task,
		"context": task.ContextSnapshot,
		"report":  task.Report,
	}
	result, err := r.aiClient.Chat(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "model chat is unavailable"})
		return
	}
	result.Message = stripThinkBlocks(result.Message)
	c.JSON(http.StatusOK, result)
}

func (r *Router) aiChat(c *gin.Context) {
	var req domain.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat payload"})
		return
	}
	if len(req.Messages) == 0 || strings.TrimSpace(req.Messages[len(req.Messages)-1].Content) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
		return
	}
	if req.Context == nil {
		req.Context = r.store.Diagnosis().ContextSnapshot
	}
	if isModelIdentityQuestion(req.Messages[len(req.Messages)-1].Content) {
		model := r.store.ModelStatus().Model
		c.JSON(http.StatusOK, domain.ChatResponse{
			Model:   model,
			Message: "我是当前 AIOps CMDB 系统接入的本地大模型助手，当前配置模型为 " + model + "。可以协助你做告警分析、资产关系理解、故障排查和 SOP 建议。",
		})
		return
	}

	result, err := r.aiClient.Chat(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "model chat is unavailable"})
		return
	}
	result.Message = stripThinkBlocks(result.Message)
	c.JSON(http.StatusOK, result)
}

var thinkBlockPattern = regexp.MustCompile(`(?is)<think>.*?</think>`)

func stripThinkBlocks(text string) string {
	return strings.TrimSpace(thinkBlockPattern.ReplaceAllString(text, ""))
}

func isModelIdentityQuestion(text string) bool {
	normalized := strings.ToLower(strings.TrimSpace(text))
	if normalized == "" {
		return false
	}
	patterns := []string{
		"你现在是什么模型",
		"你是什么模型",
		"你是哪个模型",
		"你用的什么模型",
		"你是谁",
		"什么模型",
		"which model",
		"what model",
		"who are you",
	}
	for _, pattern := range patterns {
		if strings.Contains(normalized, pattern) {
			return true
		}
	}
	return false
}

func parseAssetCSV(reader io.Reader) ([]domain.AssetImportAsset, int, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	rows, err := csvReader.ReadAll()
	if err != nil {
		return nil, 0, err
	}
	if len(rows) < 2 {
		return nil, 0, errors.New("csv requires a header and at least one data row")
	}

	headers := map[string]int{}
	for index, header := range rows[0] {
		headers[normalizeHeader(header)] = index
	}
	if _, ok := headers["name"]; !ok {
		return nil, 0, errors.New("csv header requires name")
	}
	if _, ok := headers["type"]; !ok {
		return nil, 0, errors.New("csv header requires type")
	}

	assets := []domain.AssetImportAsset{}
	failed := 0
	for rowIndex, row := range rows[1:] {
		name := csvCell(row, headers, "name")
		assetType := csvCell(row, headers, "type")
		if name == "" || assetType == "" {
			failed++
			continue
		}

		id := csvCell(row, headers, "id")
		if id == "" {
			id = makeAssetID(name, rowIndex)
		}
		assets = append(assets, domain.AssetImportAsset{
			ID:          id,
			Name:        name,
			Type:        strings.ToLower(assetType),
			Environment: csvCell(row, headers, "environment"),
			Owner:       csvCell(row, headers, "owner"),
			Status:      csvCell(row, headers, "status"),
			IP:          csvCell(row, headers, "ip"),
			ParentID:    csvCell(row, headers, "parentid"),
		})
	}
	return assets, failed, nil
}

func csvCell(row []string, headers map[string]int, key string) string {
	index, ok := headers[key]
	if !ok || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}

func normalizeHeader(value string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "_", ""))
}

func makeAssetID(name string, rowIndex int) string {
	id := strings.ToLower(strings.TrimSpace(name))
	replacer := strings.NewReplacer(" ", "-", "_", "-", ".", "-", "/", "-", ":", "-")
	id = replacer.Replace(id)
	id = strings.Trim(id, "-")
	if id == "" {
		return "asset-row-" + strconv.Itoa(rowIndex+1)
	}
	return id
}
