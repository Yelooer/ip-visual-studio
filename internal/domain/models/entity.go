package models

import (
	"encoding/json"
	"videoBackend/internal/domain/shared"
)

type ModelProvider struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	Name          string          `gorm:"column:name;type:varchar(255);not null"`
	ProviderType  string          `gorm:"column:provider_type;type:varchar(20);not null;index:idx_model_providers_type_active_priority"`
	ExecutorClass string          `gorm:"column:executor_class;type:varchar(255);not null"`
	APIURL        string          `gorm:"column:api_url;type:varchar(200);not null"`
	APIKey        string          `gorm:"column:api_key;type:varchar(512);not null"`
	ModelName     string          `gorm:"column:model_name;type:varchar(255);not null"`
	MaxTokens     int             `gorm:"column:max_tokens;not null;default:2000"`
	Temperature   float64         `gorm:"column:temperature;not null;default:0.7"`
	TopP          float64         `gorm:"column:top_p;not null;default:1.0"`
	Timeout       int             `gorm:"column:timeout;not null;default:60"`
	IsActive      bool            `gorm:"column:is_active;not null;default:true;index:idx_model_providers_type_active_priority"`
	Priority      int             `gorm:"column:priority;not null;default:0;index:idx_model_providers_type_active_priority,sort:desc"`
	RateLimitRPM  int             `gorm:"column:rate_limit_rpm;not null;default:60"`
	RateLimitRPD  int             `gorm:"column:rate_limit_rpd;not null;default:1000"`
	ExtraConfig   json.RawMessage `gorm:"column:extra_config;type:json"`
}

func (ModelProvider) TableName() string {
	return "model_providers"
}

func (ModelProvider) TableComment() string {
	return "模型提供方配置表"
}

type VendorConnectionConfig struct {
	ID         uint   `gorm:"column:id;primaryKey;autoIncrement"`
	UserID     uint   `gorm:"column:user_id;not null;uniqueIndex:uniq_vendor_connection,priority:1;index:idx_vendor_connection_user_vendor_capability"`
	Vendor     string `gorm:"column:vendor;type:varchar(64);not null;uniqueIndex:uniq_vendor_connection,priority:2;index:idx_vendor_connection_user_vendor_capability"`
	Capability string `gorm:"column:capability;type:varchar(20);not null;uniqueIndex:uniq_vendor_connection,priority:3;index:idx_vendor_connection_user_vendor_capability"`
	APIKey     string `gorm:"column:api_key;type:varchar(512);not null"`
	APIURL     string `gorm:"column:api_url;type:varchar(200);not null"`
	shared.Timestamps
}

func (VendorConnectionConfig) TableName() string {
	return "vendor_connection_configs"
}

func (VendorConnectionConfig) TableComment() string {
	return "厂商连接配置表"
}

type ModelUsageLog struct {
	shared.UUIDPrimaryKey
	shared.CreatedAtOnly
	ModelProviderID string          `gorm:"column:model_provider_id;type:char(32);not null;index:idx_model_usage_provider_created"`
	RequestData     json.RawMessage `gorm:"column:request_data;type:json"`
	ResponseData    json.RawMessage `gorm:"column:response_data;type:json"`
	TokensUsed      int             `gorm:"column:tokens_used;not null;default:0"`
	LatencyMS       int             `gorm:"column:latency_ms;not null;default:0"`
	Status          string          `gorm:"column:status;type:varchar(20);not null;default:'success'"`
	ErrorMessage    string          `gorm:"column:error_message;type:text;not null"`
	ProjectID       *string         `gorm:"column:project_id;type:char(32);index:idx_model_usage_project_stage,priority:1"`
	StageType       string          `gorm:"column:stage_type;type:varchar(20);not null;index:idx_model_usage_project_stage,priority:2"`
}

func (ModelUsageLog) TableName() string {
	return "model_usage_logs"
}

func (ModelUsageLog) TableComment() string {
	return "模型调用日志表"
}
