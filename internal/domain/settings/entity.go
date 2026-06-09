package settings

import "videoBackend/internal/domain/shared"

const DefaultVideoProviderSettingKey = "default"

type VideoProviderSetting struct {
	ID                    uint   `gorm:"column:id;primaryKey;autoIncrement"`
	ConfigKey             string `gorm:"column:config_key;type:varchar(32);not null;uniqueIndex"`
	ProviderType          string `gorm:"column:provider_type;type:varchar(32);not null;default:'generic'"`
	APIURL                string `gorm:"column:api_url;type:varchar(500);not null"`
	APIKey                string `gorm:"column:api_key;type:varchar(512);not null"`
	AccessKey             string `gorm:"column:access_key;type:varchar(512);not null;default:''"`
	SecretKey             string `gorm:"column:secret_key;type:varchar(512);not null;default:''"`
	ModelName             string `gorm:"column:model_name;type:varchar(255);not null"`
	DurationSeconds       int    `gorm:"column:duration_seconds;not null;default:5"`
	RequestTimeoutSeconds int    `gorm:"column:request_timeout_seconds;not null;default:60"`
	TaskStatusURL         string `gorm:"column:task_status_url;type:varchar(1000);not null"`
	PublicBaseURL         string `gorm:"column:public_base_url;type:varchar(500);not null;default:''"`
	Region                string `gorm:"column:region;type:varchar(64);not null;default:'cn-north-1'"`
	Service               string `gorm:"column:service;type:varchar(64);not null;default:'cv'"`
	RequestKey            string `gorm:"column:request_key;type:varchar(255);not null;default:''"`
	APIVersion            string `gorm:"column:api_version;type:varchar(64);not null;default:'2022-08-31'"`
	SubmitAction          string `gorm:"column:submit_action;type:varchar(128);not null;default:'CVSync2AsyncSubmitTask'"`
	QueryAction           string `gorm:"column:query_action;type:varchar(128);not null;default:'CVSync2AsyncGetResult'"`
	Ratio                 string `gorm:"column:ratio;type:varchar(16);not null;default:'9:16'"`
	DurationMode          string `gorm:"column:duration_mode;type:varchar(32);not null;default:'～15s'"`
	Language              string `gorm:"column:language;type:varchar(64);not null;default:'Chinese'"`
	EnableWatermark       bool   `gorm:"column:enable_watermark;not null;default:false"`
	shared.Timestamps
}

func (VideoProviderSetting) TableName() string {
	return "video_provider_settings"
}

func (VideoProviderSetting) TableComment() string {
	return "视频代理配置表"
}
