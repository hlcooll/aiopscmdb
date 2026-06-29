package config

import (
	"fmt"
	"os"
	"path/filepath"

	"aiops-cmdb/services/api-go/internal/configfile"
)

type Config struct {
	ListenAddr string

	Database DatabaseConfig
	Redis    RedisConfig
	AI       AIServiceConfig
	Model    ModelConfig
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

func (c DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host,
		c.Port,
		c.User,
		c.Password,
		c.Name,
		c.SSLMode,
	)
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type AIServiceConfig struct {
	URL string
}

type ModelConfig struct {
	Provider       string
	Name           string
	BaseURL        string
	Model          string
	APIKey         string
	TimeoutSeconds int
	StreamEnabled  bool
}

func Load() Config {
	path := getEnv("AIOPS_API_CONFIG", defaultConfigPath())
	values, err := configfile.Load(path)
	if err != nil {
		values = map[string]string{}
	}

	cfg := Config{
		ListenAddr: configfile.String(values, "server.listen_addr", ":8080"),
		Database: DatabaseConfig{
			Host:     configfile.String(values, "database.host", "localhost"),
			Port:     configfile.Int(values, "database.port", 15432),
			User:     configfile.String(values, "database.user", "postgres"),
			Password: configfile.String(values, "database.password", ""),
			Name:     configfile.String(values, "database.name", "appdb"),
			SSLMode:  configfile.String(values, "database.ssl_mode", "disable"),
		},
		Redis: RedisConfig{
			Addr:     configfile.String(values, "redis.addr", "localhost:16379"),
			Password: configfile.String(values, "redis.password", ""),
			DB:       configfile.Int(values, "redis.db", 0),
		},
		AI: AIServiceConfig{
			URL: configfile.String(values, "ai_service.url", "http://localhost:8090"),
		},
		Model: ModelConfig{
			Provider:       configfile.String(values, "model.provider", "vllm"),
			Name:           configfile.String(values, "model.name", "local-qwq-32b"),
			BaseURL:        configfile.String(values, "model.base_url", "http://localhost:8000/v1"),
			Model:          configfile.String(values, "model.model", "qwq-32b"),
			APIKey:         configfile.String(values, "model.api_key", "EMPTY"),
			TimeoutSeconds: configfile.Int(values, "model.timeout_seconds", 120),
			StreamEnabled:  configfile.Bool(values, "model.stream_enabled", true),
		},
	}

	cfg.ListenAddr = getEnv("API_LISTEN_ADDR", cfg.ListenAddr)
	cfg.AI.URL = getEnv("AI_SERVICE_URL", cfg.AI.URL)
	cfg.Database.Password = getEnv("POSTGRES_PASSWORD", cfg.Database.Password)
	cfg.Redis.Password = getEnv("REDIS_PASSWORD", cfg.Redis.Password)
	cfg.Model.APIKey = getEnv("VLLM_API_KEY", cfg.Model.APIKey)
	cfg.Model.BaseURL = getEnv("VLLM_BASE_URL", cfg.Model.BaseURL)
	cfg.Model.Model = getEnv("VLLM_MODEL", cfg.Model.Model)

	return cfg
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func defaultConfigPath() string {
	candidates := []string{
		"config.yml",
		filepath.Join("..", "..", "config", "api.yaml"),
		filepath.Join("config", "api.yaml"),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return "config.yml"
}
