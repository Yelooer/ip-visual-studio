package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App        AppConfig
	Server     ServerConfig
	CORS       CORSConfig
	Logs       LogConfig
	Storage    StorageConfig
	Redis      RedisConfig
	Queue      QueueConfig
	Jianying   JianyingConfig
	Agent      AgentConfig
	AIProfiles AIProfilesConfig
	MySQL      MySQLConfig
}

type AppConfig struct {
	Name     string
	BasePath string
	Debug    bool
}

type ServerConfig struct {
	Port string
}

type CORSConfig struct {
	AllowAllOrigins bool
	AllowedOrigins  []string
}

type LogConfig struct {
	FileName      string
	TextFormat    string
	TimePrecision string
	MaxSizeMB     int
	MaxBackups    int
	MaxAgeDays    int
	Compress      bool
}

type StorageConfig struct {
	MediaURL    string
	MediaRoot   string
	StorageURL  string
	StorageRoot string
	ImageDir    string
	VideoDir    string
	DateLayout  string
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	QueueDB  int
	ResultDB int
	PubSubDB int
	CacheDB  int
	Prefix   string
}

type QueueConfig struct {
	VisibilityTimeoutSec int
	AcceptContent        []string
	TaskSerializer       string
	ResultSerializer     string
	Timezone             string
}

type JianyingConfig struct {
	DraftFolder string
}

type AgentConfig struct {
	ServerBaseURL         string
	ServerUsername        string
	ServerPassword        string
	MCPAccessToken        string
	ModelProviderID       string
	ModelID               string
	ModelVariant          string
	RemoteAgentName       string
	ShowFreeModels        bool
	OpenCodeConfigFile    string
	ManagedProviderPrefix string
	DefaultProviderNPM    string
}

type AIProfilesConfig struct {
	File string
}

type MySQLConfig struct {
	Enabled                bool
	SlowThresholdSeconds   int
	Host                   string
	Database               string
	Port                   int
	Prefix                 string
	User                   string
	Pass                   string
	Charset                string
	ConnMaxLifetimeSeconds int
	MaxIdleConns           int
	MaxOpenConns           int
}

func Load(basePath string) (*Config, error) {
	appViper := viper.New()
	appViper.SetConfigFile(filepath.Join(basePath, "config", "config.yml"))
	if err := appViper.ReadInConfig(); err != nil && !isConfigFileMissing(err) {
		return nil, fmt.Errorf("read config.yml: %w", err)
	}

	dbViper := viper.New()
	dbViper.SetConfigFile(filepath.Join(basePath, "config", "gorm_v2.yml"))
	if err := dbViper.ReadInConfig(); err != nil && !isConfigFileMissing(err) {
		return nil, fmt.Errorf("read gorm_v2.yml: %w", err)
	}

	homeDir, _ := os.UserHomeDir()

	cfg := &Config{
		App: AppConfig{
			Name:     appViper.GetString("App.Name"),
			BasePath: basePath,
			Debug:    appViper.GetBool("App.Debug"),
		},
		Server: ServerConfig{
			Port: appViper.GetString("Server.Port"),
		},
		CORS: CORSConfig{
			AllowAllOrigins: appViper.GetBool("CORS.AllowAllOrigins"),
			AllowedOrigins:  appViper.GetStringSlice("CORS.AllowedOrigins"),
		},
		Logs: LogConfig{
			FileName:      appViper.GetString("Logs.FileName"),
			TextFormat:    appViper.GetString("Logs.TextFormat"),
			TimePrecision: appViper.GetString("Logs.TimePrecision"),
			MaxSizeMB:     appViper.GetInt("Logs.MaxSizeMB"),
			MaxBackups:    appViper.GetInt("Logs.MaxBackups"),
			MaxAgeDays:    appViper.GetInt("Logs.MaxAgeDays"),
			Compress:      appViper.GetBool("Logs.Compress"),
		},
		Storage: StorageConfig{
			MediaURL:    appViper.GetString("Storage.MediaURL"),
			MediaRoot:   appViper.GetString("Storage.MediaRoot"),
			StorageURL:  appViper.GetString("Storage.StorageURL"),
			StorageRoot: appViper.GetString("Storage.StorageRoot"),
			ImageDir:    appViper.GetString("Storage.ImageDir"),
			VideoDir:    appViper.GetString("Storage.VideoDir"),
			DateLayout:  appViper.GetString("Storage.DateLayout"),
		},
		Redis: RedisConfig{
			Host:     appViper.GetString("Redis.Host"),
			Port:     appViper.GetInt("Redis.Port"),
			Password: appViper.GetString("Redis.Password"),
			QueueDB:  appViper.GetInt("Redis.QueueDB"),
			ResultDB: appViper.GetInt("Redis.ResultDB"),
			PubSubDB: appViper.GetInt("Redis.PubSubDB"),
			CacheDB:  appViper.GetInt("Redis.CacheDB"),
			Prefix:   appViper.GetString("Redis.Prefix"),
		},
		Queue: QueueConfig{
			VisibilityTimeoutSec: appViper.GetInt("Queue.VisibilityTimeoutSec"),
			AcceptContent:        appViper.GetStringSlice("Queue.AcceptContent"),
			TaskSerializer:       appViper.GetString("Queue.TaskSerializer"),
			ResultSerializer:     appViper.GetString("Queue.ResultSerializer"),
			Timezone:             appViper.GetString("Queue.Timezone"),
		},
		Jianying: JianyingConfig{
			DraftFolder: appViper.GetString("Jianying.DraftFolder"),
		},
		Agent: AgentConfig{
			ServerBaseURL:         appViper.GetString("Agent.ServerBaseURL"),
			ServerUsername:        appViper.GetString("Agent.ServerUsername"),
			ServerPassword:        appViper.GetString("Agent.ServerPassword"),
			MCPAccessToken:        appViper.GetString("Agent.MCPAccessToken"),
			ModelProviderID:       appViper.GetString("Agent.ModelProviderID"),
			ModelID:               appViper.GetString("Agent.ModelID"),
			ModelVariant:          appViper.GetString("Agent.ModelVariant"),
			RemoteAgentName:       appViper.GetString("Agent.RemoteAgentName"),
			ShowFreeModels:        appViper.GetBool("Agent.ShowFreeModels"),
			OpenCodeConfigFile:    appViper.GetString("Agent.OpenCodeConfigFile"),
			ManagedProviderPrefix: appViper.GetString("Agent.ManagedProviderPrefix"),
			DefaultProviderNPM:    appViper.GetString("Agent.DefaultProviderNPM"),
		},
		AIProfiles: AIProfilesConfig{
			File: appViper.GetString("AIProfiles.File"),
		},
		MySQL: MySQLConfig{
			Enabled:                dbViper.GetInt("Gormv2.Mysql.IsInitGlobalGormMysql") == 1,
			SlowThresholdSeconds:   dbViper.GetInt("Gormv2.Mysql.SlowThreshold"),
			Host:                   dbViper.GetString("Gormv2.Mysql.Write.Host"),
			Database:               dbViper.GetString("Gormv2.Mysql.Write.DataBase"),
			Port:                   dbViper.GetInt("Gormv2.Mysql.Write.Port"),
			Prefix:                 dbViper.GetString("Gormv2.Mysql.Write.Prefix"),
			User:                   dbViper.GetString("Gormv2.Mysql.Write.User"),
			Pass:                   dbViper.GetString("Gormv2.Mysql.Write.Pass"),
			Charset:                dbViper.GetString("Gormv2.Mysql.Write.Charset"),
			ConnMaxLifetimeSeconds: dbViper.GetInt("Gormv2.Mysql.Write.SetConnMaxLifetime"),
			MaxIdleConns:           dbViper.GetInt("Gormv2.Mysql.Write.SetMaxIdleConns"),
			MaxOpenConns:           dbViper.GetInt("Gormv2.Mysql.Write.SetMaxOpenConns"),
		},
	}

	applyDefaults(cfg, homeDir)
	applyEnvOverrides(cfg)
	return cfg, nil
}

func isConfigFileMissing(err error) bool {
	if err == nil {
		return false
	}
	if os.IsNotExist(err) {
		return true
	}
	var notFound viper.ConfigFileNotFoundError
	return errors.As(err, &notFound)
}

func applyEnvOverrides(cfg *Config) {
	cfg.App.Debug = envBool("VIDEO_BACKEND_DEBUG", cfg.App.Debug)
	cfg.Server.Port = envString("VIDEO_BACKEND_SERVER_PORT", cfg.Server.Port)

	cfg.CORS.AllowAllOrigins = envBool("VIDEO_BACKEND_CORS_ALLOW_ALL_ORIGINS", cfg.CORS.AllowAllOrigins)
	cfg.CORS.AllowedOrigins = envStringSlice("VIDEO_BACKEND_CORS_ALLOWED_ORIGINS", cfg.CORS.AllowedOrigins)

	cfg.Logs.FileName = envString("VIDEO_BACKEND_LOG_FILE", cfg.Logs.FileName)

	cfg.Storage.MediaURL = envString("VIDEO_BACKEND_MEDIA_URL", cfg.Storage.MediaURL)
	cfg.Storage.MediaRoot = envString("VIDEO_BACKEND_MEDIA_ROOT", cfg.Storage.MediaRoot)
	cfg.Storage.StorageURL = envString("VIDEO_BACKEND_STORAGE_URL", cfg.Storage.StorageURL)
	cfg.Storage.StorageRoot = envString("VIDEO_BACKEND_STORAGE_ROOT", cfg.Storage.StorageRoot)
	cfg.Storage.ImageDir = envString("VIDEO_BACKEND_IMAGE_DIR", cfg.Storage.ImageDir)
	cfg.Storage.VideoDir = envString("VIDEO_BACKEND_VIDEO_DIR", cfg.Storage.VideoDir)

	cfg.Redis.Host = envString("VIDEO_BACKEND_REDIS_HOST", cfg.Redis.Host)
	cfg.Redis.Port = envInt("VIDEO_BACKEND_REDIS_PORT", cfg.Redis.Port)
	cfg.Redis.Password = envString("VIDEO_BACKEND_REDIS_PASSWORD", cfg.Redis.Password)
	cfg.Redis.QueueDB = envInt("VIDEO_BACKEND_REDIS_QUEUE_DB", cfg.Redis.QueueDB)
	cfg.Redis.ResultDB = envInt("VIDEO_BACKEND_REDIS_RESULT_DB", cfg.Redis.ResultDB)
	cfg.Redis.PubSubDB = envInt("VIDEO_BACKEND_REDIS_PUBSUB_DB", cfg.Redis.PubSubDB)
	cfg.Redis.CacheDB = envInt("VIDEO_BACKEND_REDIS_CACHE_DB", cfg.Redis.CacheDB)
	cfg.Redis.Prefix = envString("VIDEO_BACKEND_REDIS_PREFIX", cfg.Redis.Prefix)

	cfg.Jianying.DraftFolder = envString("VIDEO_BACKEND_JIANYING_DRAFT_FOLDER", cfg.Jianying.DraftFolder)

	cfg.Agent.ServerBaseURL = envString("VIDEO_BACKEND_AGENT_SERVER_BASE_URL", cfg.Agent.ServerBaseURL)
	cfg.Agent.ServerUsername = envString("VIDEO_BACKEND_AGENT_SERVER_USERNAME", cfg.Agent.ServerUsername)
	cfg.Agent.ServerPassword = envString("VIDEO_BACKEND_AGENT_SERVER_PASSWORD", cfg.Agent.ServerPassword)
	cfg.Agent.MCPAccessToken = envString("VIDEO_BACKEND_AGENT_MCP_ACCESS_TOKEN", cfg.Agent.MCPAccessToken)
	cfg.Agent.ModelProviderID = envString("VIDEO_BACKEND_AGENT_MODEL_PROVIDER_ID", cfg.Agent.ModelProviderID)
	cfg.Agent.ModelID = envString("VIDEO_BACKEND_AGENT_MODEL_ID", cfg.Agent.ModelID)
	cfg.Agent.ModelVariant = envString("VIDEO_BACKEND_AGENT_MODEL_VARIANT", cfg.Agent.ModelVariant)
	cfg.Agent.RemoteAgentName = envString("VIDEO_BACKEND_AGENT_REMOTE_AGENT_NAME", cfg.Agent.RemoteAgentName)
	cfg.Agent.ShowFreeModels = envBool("VIDEO_BACKEND_AGENT_SHOW_FREE_MODELS", cfg.Agent.ShowFreeModels)
	cfg.Agent.OpenCodeConfigFile = envString("VIDEO_BACKEND_AGENT_OPENCODE_CONFIG_FILE", cfg.Agent.OpenCodeConfigFile)

	cfg.AIProfiles.File = envString("VIDEO_BACKEND_AI_PROFILES_FILE", cfg.AIProfiles.File)

	cfg.MySQL.Enabled = envBool("VIDEO_BACKEND_MYSQL_ENABLED", cfg.MySQL.Enabled)
	cfg.MySQL.Host = envString("VIDEO_BACKEND_MYSQL_HOST", cfg.MySQL.Host)
	cfg.MySQL.Database = envString("VIDEO_BACKEND_MYSQL_DATABASE", cfg.MySQL.Database)
	cfg.MySQL.Port = envInt("VIDEO_BACKEND_MYSQL_PORT", cfg.MySQL.Port)
	cfg.MySQL.Prefix = envString("VIDEO_BACKEND_MYSQL_PREFIX", cfg.MySQL.Prefix)
	cfg.MySQL.User = envString("VIDEO_BACKEND_MYSQL_USER", cfg.MySQL.User)
	cfg.MySQL.Pass = envString("VIDEO_BACKEND_MYSQL_PASSWORD", cfg.MySQL.Pass)
	cfg.MySQL.Charset = envString("VIDEO_BACKEND_MYSQL_CHARSET", cfg.MySQL.Charset)
	cfg.MySQL.ConnMaxLifetimeSeconds = envInt("VIDEO_BACKEND_MYSQL_CONN_MAX_LIFETIME_SECONDS", cfg.MySQL.ConnMaxLifetimeSeconds)
	cfg.MySQL.MaxIdleConns = envInt("VIDEO_BACKEND_MYSQL_MAX_IDLE_CONNS", cfg.MySQL.MaxIdleConns)
	cfg.MySQL.MaxOpenConns = envInt("VIDEO_BACKEND_MYSQL_MAX_OPEN_CONNS", cfg.MySQL.MaxOpenConns)
}

func envString(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envStringSlice(key string, fallback []string) []string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			result = append(result, item)
		}
	}
	if len(result) == 0 {
		return fallback
	}
	return result
}

func applyDefaults(cfg *Config, homeDir string) {
	if cfg.App.Name == "" {
		cfg.App.Name = "videoBackend"
	}
	if cfg.Server.Port == "" {
		cfg.Server.Port = ":5000"
	}

	if cfg.Logs.FileName == "" {
		cfg.Logs.FileName = "storage/logs/videoBackend.logs"
	}
	if cfg.Logs.TextFormat == "" {
		cfg.Logs.TextFormat = "json"
	}
	if cfg.Logs.TimePrecision == "" {
		cfg.Logs.TimePrecision = "millisecond"
	}
	if cfg.Logs.MaxSizeMB == 0 {
		cfg.Logs.MaxSizeMB = 10
	}
	if cfg.Logs.MaxBackups == 0 {
		cfg.Logs.MaxBackups = 7
	}
	if cfg.Logs.MaxAgeDays == 0 {
		cfg.Logs.MaxAgeDays = 15
	}

	if cfg.Storage.MediaURL == "" {
		cfg.Storage.MediaURL = "/media/"
	}
	if cfg.Storage.MediaRoot == "" {
		cfg.Storage.MediaRoot = "pythonbackend/media"
	}
	if cfg.Storage.StorageURL == "" {
		cfg.Storage.StorageURL = "/storage/"
	}
	if cfg.Storage.StorageRoot == "" {
		cfg.Storage.StorageRoot = "storage"
	}
	if cfg.Storage.ImageDir == "" {
		cfg.Storage.ImageDir = "image"
	}
	if cfg.Storage.VideoDir == "" {
		cfg.Storage.VideoDir = "video"
	}
	if cfg.Storage.DateLayout == "" {
		cfg.Storage.DateLayout = "2006-01-02"
	}

	if cfg.Redis.Host == "" {
		cfg.Redis.Host = "localhost"
	}
	if cfg.Redis.Port == 0 {
		cfg.Redis.Port = 6379
	}
	if cfg.Redis.Prefix == "" {
		cfg.Redis.Prefix = "video_backend"
	}
	if cfg.Redis.ResultDB == 0 {
		cfg.Redis.ResultDB = 1
	}
	if cfg.Redis.PubSubDB == 0 {
		cfg.Redis.PubSubDB = 2
	}
	if cfg.Redis.CacheDB == 0 {
		cfg.Redis.CacheDB = 4
	}

	if cfg.Queue.VisibilityTimeoutSec == 0 {
		cfg.Queue.VisibilityTimeoutSec = 3600 * 3
	}
	if len(cfg.Queue.AcceptContent) == 0 {
		cfg.Queue.AcceptContent = []string{"json"}
	}
	if cfg.Queue.TaskSerializer == "" {
		cfg.Queue.TaskSerializer = "json"
	}
	if cfg.Queue.ResultSerializer == "" {
		cfg.Queue.ResultSerializer = "json"
	}
	if cfg.Queue.Timezone == "" {
		cfg.Queue.Timezone = "Asia/Shanghai"
	}

	if cfg.Jianying.DraftFolder == "" {
		cfg.Jianying.DraftFolder = ""
	}

	if cfg.Agent.ServerBaseURL == "" {
		cfg.Agent.ServerBaseURL = "http://127.0.0.1:9002"
	}
	if cfg.Agent.OpenCodeConfigFile == "" && homeDir != "" {
		cfg.Agent.OpenCodeConfigFile = filepath.Join(homeDir, ".config", "opencode", "opencode.json")
	}
	if cfg.Agent.ManagedProviderPrefix == "" {
		cfg.Agent.ManagedProviderPrefix = "ai_story"
	}
	if cfg.Agent.DefaultProviderNPM == "" {
		cfg.Agent.DefaultProviderNPM = "@ai-sdk/openai-compatible"
	}

	if cfg.AIProfiles.File == "" {
		cfg.AIProfiles.File = "config/ai_model_profiles.yaml"
	}

	if cfg.MySQL.Charset == "" {
		cfg.MySQL.Charset = "utf8mb4"
	}
	if cfg.MySQL.Port == 0 {
		cfg.MySQL.Port = 3306
	}
	if cfg.MySQL.ConnMaxLifetimeSeconds == 0 {
		cfg.MySQL.ConnMaxLifetimeSeconds = 60
	}
	if cfg.MySQL.MaxIdleConns == 0 {
		cfg.MySQL.MaxIdleConns = 10
	}
	if cfg.MySQL.MaxOpenConns == 0 {
		cfg.MySQL.MaxOpenConns = 128
	}
}
