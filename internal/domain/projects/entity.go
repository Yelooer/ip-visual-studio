package projects

import (
	"encoding/json"
	"time"
	"videoBackend/internal/domain/shared"
)

type Series struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	Name        string `gorm:"column:name;type:varchar(255);not null"`
	Description string `gorm:"column:description;type:text;not null"`
	UserID      uint   `gorm:"column:user_id;not null;index:idx_series_user_created"`
}

func (Series) TableName() string {
	return "series"
}

func (Series) TableComment() string {
	return "作品系列表"
}

type Project struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	Name                string     `gorm:"column:name;type:varchar(255);not null"`
	Description         string     `gorm:"column:description;type:text;not null"`
	EpisodeNumber       *int       `gorm:"column:episode_number;uniqueIndex:uniq_series_episode_number,priority:2"`
	EpisodeTitle        string     `gorm:"column:episode_title;type:varchar(255);not null"`
	SortOrder           int        `gorm:"column:sort_order;not null;default:0;index:idx_projects_series_sort,priority:2"`
	OriginalTopic       string     `gorm:"column:original_topic;type:text;not null"`
	Status              string     `gorm:"column:status;type:varchar(20);not null;index:idx_projects_user_status_created,priority:2"`
	JianyingDraftPath   string     `gorm:"column:jianying_draft_path;type:varchar(500);not null"`
	CompletedAt         *time.Time `gorm:"column:completed_at"`
	PromptTemplateSetID *string    `gorm:"column:prompt_template_set_id;type:char(32)"`
	SeriesID            *string    `gorm:"column:series_id;type:char(32);uniqueIndex:uniq_series_episode_number,priority:1;index:idx_projects_series_sort,priority:1"`
	UserID              uint       `gorm:"column:user_id;not null;index:idx_projects_user_status_created,priority:1"`
	ScreenplayID        *string    `gorm:"column:screenplay_id;type:char(32)"`
}

func (Project) TableName() string {
	return "projects"
}

func (Project) TableComment() string {
	return "项目表"
}

type ProjectStage struct {
	shared.UUIDPrimaryKey
	ProjectID    string          `gorm:"column:project_id;type:char(32);not null;uniqueIndex:uniq_project_stage,priority:1"`
	StageType    string          `gorm:"column:stage_type;type:varchar(20);not null;uniqueIndex:uniq_project_stage,priority:2"`
	Status       string          `gorm:"column:status;type:varchar(20);not null;default:'pending'"`
	InputData    json.RawMessage `gorm:"column:input_data;type:json"`
	OutputData   json.RawMessage `gorm:"column:output_data;type:json"`
	RetryCount   int             `gorm:"column:retry_count;not null;default:0"`
	MaxRetries   int             `gorm:"column:max_retries;not null;default:3"`
	ErrorMessage string          `gorm:"column:error_message;type:text;not null"`
	StartedAt    *time.Time      `gorm:"column:started_at"`
	CompletedAt  *time.Time      `gorm:"column:completed_at"`
	CreatedAt    time.Time       `gorm:"column:created_at;autoCreateTime"`
}

func (ProjectStage) TableName() string {
	return "project_stages"
}

func (ProjectStage) TableComment() string {
	return "项目阶段表"
}

type ProjectModelConfig struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	ProjectID           string `gorm:"column:project_id;type:char(32);not null;uniqueIndex"`
	LoadBalanceStrategy string `gorm:"column:load_balance_strategy;type:varchar(20);not null;default:'weighted'"`
}

func (ProjectModelConfig) TableName() string {
	return "project_model_configs"
}

func (ProjectModelConfig) TableComment() string {
	return "项目模型配置表"
}

type ProjectModelConfigRewriteProvider struct {
	ID                   uint   `gorm:"column:id;primaryKey;autoIncrement"`
	ProjectModelConfigID string `gorm:"column:projectmodelconfig_id;type:char(32);not null;uniqueIndex:uniq_project_rewrite_provider,priority:1"`
	ModelProviderID      string `gorm:"column:modelprovider_id;type:char(32);not null;uniqueIndex:uniq_project_rewrite_provider,priority:2"`
}

func (ProjectModelConfigRewriteProvider) TableName() string {
	return "project_model_configs_rewrite_providers"
}

func (ProjectModelConfigRewriteProvider) TableComment() string {
	return "项目改写模型关联表"
}

type ProjectModelConfigStoryboardProvider struct {
	ID                   uint   `gorm:"column:id;primaryKey;autoIncrement"`
	ProjectModelConfigID string `gorm:"column:projectmodelconfig_id;type:char(32);not null;uniqueIndex:uniq_project_storyboard_provider,priority:1"`
	ModelProviderID      string `gorm:"column:modelprovider_id;type:char(32);not null;uniqueIndex:uniq_project_storyboard_provider,priority:2"`
}

func (ProjectModelConfigStoryboardProvider) TableName() string {
	return "project_model_configs_storyboard_providers"
}

func (ProjectModelConfigStoryboardProvider) TableComment() string {
	return "项目分镜模型关联表"
}

type ProjectModelConfigImageProvider struct {
	ID                   uint   `gorm:"column:id;primaryKey;autoIncrement"`
	ProjectModelConfigID string `gorm:"column:projectmodelconfig_id;type:char(32);not null;uniqueIndex:uniq_project_image_provider,priority:1"`
	ModelProviderID      string `gorm:"column:modelprovider_id;type:char(32);not null;uniqueIndex:uniq_project_image_provider,priority:2"`
}

func (ProjectModelConfigImageProvider) TableName() string {
	return "project_model_configs_image_providers"
}

func (ProjectModelConfigImageProvider) TableComment() string {
	return "项目文生图模型关联表"
}

type ProjectModelConfigCameraProvider struct {
	ID                   uint   `gorm:"column:id;primaryKey;autoIncrement"`
	ProjectModelConfigID string `gorm:"column:projectmodelconfig_id;type:char(32);not null;uniqueIndex:uniq_project_camera_provider,priority:1"`
	ModelProviderID      string `gorm:"column:modelprovider_id;type:char(32);not null;uniqueIndex:uniq_project_camera_provider,priority:2"`
}

func (ProjectModelConfigCameraProvider) TableName() string {
	return "project_model_configs_camera_providers"
}

func (ProjectModelConfigCameraProvider) TableComment() string {
	return "项目运镜模型关联表"
}

type ProjectModelConfigVideoProvider struct {
	ID                   uint   `gorm:"column:id;primaryKey;autoIncrement"`
	ProjectModelConfigID string `gorm:"column:projectmodelconfig_id;type:char(32);not null;uniqueIndex:uniq_project_video_provider,priority:1"`
	ModelProviderID      string `gorm:"column:modelprovider_id;type:char(32);not null;uniqueIndex:uniq_project_video_provider,priority:2"`
}

func (ProjectModelConfigVideoProvider) TableName() string {
	return "project_model_configs_video_providers"
}

func (ProjectModelConfigVideoProvider) TableComment() string {
	return "项目视频模型关联表"
}

type EpisodeTaskQueue struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	TaskType     string          `gorm:"column:task_type;type:varchar(20);not null"`
	StageName    string          `gorm:"column:stage_name;type:varchar(32);not null"`
	Status       string          `gorm:"column:status;type:varchar(20);not null;index:idx_episode_task_series_status_created,priority:2;index:idx_episode_task_project_status_created,priority:2"`
	Payload      json.RawMessage `gorm:"column:payload;type:json"`
	CeleryTaskID string          `gorm:"column:celery_task_id;type:varchar(255);not null;index:idx_episode_task_celery_task_id"`
	StartedAt    *time.Time      `gorm:"column:started_at"`
	CompletedAt  *time.Time      `gorm:"column:completed_at"`
	CreatedByID  uint            `gorm:"column:created_by_id;not null"`
	ProjectID    string          `gorm:"column:project_id;type:char(32);not null;index:idx_episode_task_project_status_created,priority:1"`
	SeriesID     string          `gorm:"column:series_id;type:char(32);not null;index:idx_episode_task_series_status_created,priority:1"`
}

func (EpisodeTaskQueue) TableName() string {
	return "episode_task_queue"
}

func (EpisodeTaskQueue) TableComment() string {
	return "分集任务队列表"
}

type ProjectAssetBinding struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	ProjectID string `gorm:"column:project_id;type:char(32);not null;uniqueIndex:uniq_project_asset,priority:1;index:idx_project_asset_project_created"`
	AssetID   string `gorm:"column:asset_id;type:char(32);not null;uniqueIndex:uniq_project_asset,priority:2"`
}

func (ProjectAssetBinding) TableName() string {
	return "project_asset_bindings"
}

func (ProjectAssetBinding) TableComment() string {
	return "项目资产绑定表"
}
