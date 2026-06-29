package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"aiops-cmdb/services/api-go/internal/ai"
	"aiops-cmdb/services/api-go/internal/config"
	"aiops-cmdb/services/api-go/internal/domain"
	"aiops-cmdb/services/api-go/internal/httpapi"
	"aiops-cmdb/services/api-go/internal/queue"
	"aiops-cmdb/services/api-go/internal/store"
	"aiops-cmdb/services/api-go/internal/worker"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := config.Load()
	model := domain.ModelStatus{
		Provider:       cfg.Model.Provider,
		Name:           cfg.Model.Name,
		Model:          cfg.Model.Model,
		BaseURL:        cfg.Model.BaseURL,
		APIKey:         cfg.Model.APIKey,
		Online:         true,
		StatusText:     "后端配置已加载",
		StreamEnabled:  cfg.Model.StreamEnabled,
		TimeoutSeconds: cfg.Model.TimeoutSeconds,
	}

	db, err := sql.Open("pgx", cfg.Database.DSN())
	if err != nil {
		log.Printf("database open failed: %v", err)
	}
	var modelStore *store.ModelSettingsStore
	var cloudStore *store.CloudAccountStore
	var resourceStore *store.CloudResourceStore
	var localStore *store.LocalAssetStore
	var taskStore *store.DiagnosisTaskStore
	if db != nil {
		modelStore = store.NewModelSettingsStore(db)
		cloudStore = store.NewCloudAccountStore(db)
		resourceStore = store.NewCloudResourceStore(db)
		localStore = store.NewLocalAssetStore(db)
		taskStore = store.NewDiagnosisTaskStore(db)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if err := cloudStore.EnsureSchema(ctx); err != nil {
			log.Printf("cloud account schema fallback to memory: %v", err)
		}
		if err := resourceStore.EnsureSchema(ctx); err != nil {
			log.Printf("cloud resource schema unavailable: %v", err)
		}
		if err := localStore.EnsureSchema(ctx); err != nil {
			log.Printf("local asset schema unavailable: %v", err)
		}
		if err := taskStore.EnsureSchema(ctx); err != nil {
			log.Printf("diagnosis task schema unavailable: %v", err)
		}
		if sqlModel, err := modelStore.Default(ctx); err == nil {
			model = sqlModel
		} else {
			log.Printf("model settings fallback to config: %v", err)
		}
		cancel()
	}

	repo := store.NewMemoryStore(model)
	aiClient := ai.NewClient(cfg.AI.URL)
	redisQueue := queue.NewRedisStream(cfg.Redis)
	ctx := context.Background()
	if err := redisQueue.Ping(ctx); err != nil {
		log.Printf("redis unavailable, diagnosis queue disabled until redis is reachable: %v", err)
	} else if taskStore != nil {
		go worker.NewDiagnosisWorker(taskStore, redisQueue, aiClient, repo.ModelStatus).Run(ctx)
	}

	router := httpapi.NewRouter(cfg, repo, aiClient, modelStore, cloudStore, resourceStore, localStore, taskStore, redisQueue)

	log.Printf("api listening on %s", cfg.ListenAddr)
	if err := router.Run(cfg.ListenAddr); err != nil {
		log.Fatalf("api stopped: %v", err)
	}
}
