package content

import (
	"encoding/json"
	"videoBackend/internal/domain/shared"
)

type ContentRewrite struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	ProjectID          string          `gorm:"column:project_id;type:char(32);not null;uniqueIndex"`
	OriginalText       string          `gorm:"column:original_text;type:text;not null"`
	RewrittenText      string          `gorm:"column:rewritten_text;type:text;not null"`
	ModelProviderID    *string         `gorm:"column:model_provider_id;type:char(32)"`
	PromptUsed         string          `gorm:"column:prompt_used;type:text;not null"`
	GenerationMetadata json.RawMessage `gorm:"column:generation_metadata;type:json"`
}

func (ContentRewrite) TableName() string {
	return "content_rewrites"
}

func (ContentRewrite) TableComment() string {
	return "文案改写结果表"
}

type Storyboard struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	ProjectID          string          `gorm:"column:project_id;type:char(32);not null;uniqueIndex:uniq_project_sequence_storyboard,priority:1;index:idx_storyboards_project_sequence"`
	SequenceNumber     int             `gorm:"column:sequence_number;not null;uniqueIndex:uniq_project_sequence_storyboard,priority:2;index:idx_storyboards_project_sequence,priority:2"`
	SceneDescription   string          `gorm:"column:scene_description;type:text;not null"`
	NarrationText      string          `gorm:"column:narration_text;type:text;not null"`
	ImagePrompt        string          `gorm:"column:image_prompt;type:text;not null"`
	DurationSeconds    float64         `gorm:"column:duration_seconds;not null;default:3"`
	PromptUsed         string          `gorm:"column:prompt_used;type:text;not null"`
	GenerationMetadata json.RawMessage `gorm:"column:generation_metadata;type:json"`
	ModelProviderID    *string         `gorm:"column:model_provider_id;type:char(32)"`
}

func (Storyboard) TableName() string {
	return "storyboards"
}

func (Storyboard) TableComment() string {
	return "分镜表"
}

type GeneratedImage struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	StoryboardID     string          `gorm:"column:storyboard_id;type:char(32);not null;index:idx_generated_images_storyboard_status,priority:1"`
	ImageURL         string          `gorm:"column:image_url;type:varchar(1024);not null"`
	ThumbnailURL     string          `gorm:"column:thumbnail_url;type:varchar(1024);not null"`
	GenerationParams json.RawMessage `gorm:"column:generation_params;type:json"`
	ModelProviderID  *string         `gorm:"column:model_provider_id;type:char(32)"`
	Status           string          `gorm:"column:status;type:varchar(20);not null;default:'pending';index:idx_generated_images_storyboard_status,priority:2"`
	RetryCount       int             `gorm:"column:retry_count;not null;default:0"`
	FileSize         int64           `gorm:"column:file_size;not null;default:0"`
	Width            int             `gorm:"column:width;not null;default:0"`
	Height           int             `gorm:"column:height;not null;default:0"`
}

func (GeneratedImage) TableName() string {
	return "generated_images"
}

func (GeneratedImage) TableComment() string {
	return "生成图片表"
}

type CameraMovement struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	StoryboardID       string          `gorm:"column:storyboard_id;type:char(32);not null;uniqueIndex"`
	MovementType       string          `gorm:"column:movement_type;type:varchar(50);not null"`
	MovementParams     json.RawMessage `gorm:"column:movement_params;type:json"`
	ModelProviderID    *string         `gorm:"column:model_provider_id;type:char(32)"`
	PromptUsed         string          `gorm:"column:prompt_used;type:text;not null"`
	GenerationMetadata json.RawMessage `gorm:"column:generation_metadata;type:json"`
}

func (CameraMovement) TableName() string {
	return "camera_movements"
}

func (CameraMovement) TableComment() string {
	return "运镜表"
}

type GeneratedVideo struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	StoryboardID     string          `gorm:"column:storyboard_id;type:char(32);not null;index:idx_generated_videos_storyboard_status,priority:1"`
	ImageID          string          `gorm:"column:image_id;type:char(32);not null"`
	CameraMovementID string          `gorm:"column:camera_movement_id;type:char(32);not null"`
	VideoURL         string          `gorm:"column:video_url;type:varchar(1024);not null"`
	ThumbnailURL     string          `gorm:"column:thumbnail_url;type:varchar(1024);not null"`
	Duration         float64         `gorm:"column:duration;not null;default:0"`
	Width            int             `gorm:"column:width;not null;default:0"`
	Height           int             `gorm:"column:height;not null;default:0"`
	FPS              int             `gorm:"column:fps;not null;default:24"`
	FileSize         int64           `gorm:"column:file_size;not null;default:0"`
	ModelProviderID  *string         `gorm:"column:model_provider_id;type:char(32)"`
	GenerationParams json.RawMessage `gorm:"column:generation_params;type:json"`
	Status           string          `gorm:"column:status;type:varchar(20);not null;default:'pending';index:idx_generated_videos_storyboard_status,priority:2"`
	RetryCount       int             `gorm:"column:retry_count;not null;default:0"`
}

func (GeneratedVideo) TableName() string {
	return "generated_videos"
}

func (GeneratedVideo) TableComment() string {
	return "生成视频表"
}

type MultiGridImageTask struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	StoryboardID       string          `gorm:"column:storyboard_id;type:char(32);not null;index:idx_multi_grid_tasks_storyboard_status,priority:1"`
	SourceImageURL     string          `gorm:"column:source_image_url;type:varchar(1024);not null"`
	GridRows           int             `gorm:"column:grid_rows;not null;default:2"`
	GridCols           int             `gorm:"column:grid_cols;not null;default:2"`
	TileGap            int             `gorm:"column:tile_gap;not null;default:0"`
	OuterPadding       int             `gorm:"column:outer_padding;not null;default:0"`
	SplitConfig        json.RawMessage `gorm:"column:split_config;type:json"`
	GenerationParams   json.RawMessage `gorm:"column:generation_params;type:json"`
	ModelProviderID    *string         `gorm:"column:model_provider_id;type:char(32)"`
	Status             string          `gorm:"column:status;type:varchar(20);not null;default:'pending';index:idx_multi_grid_tasks_storyboard_status,priority:2"`
	PromptUsed         string          `gorm:"column:prompt_used;type:text;not null"`
	GenerationMetadata json.RawMessage `gorm:"column:generation_metadata;type:json"`
}

func (MultiGridImageTask) TableName() string {
	return "multi_grid_image_tasks"
}

func (MultiGridImageTask) TableComment() string {
	return "多宫格图片任务表"
}

type MultiGridTile struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	TaskID       string          `gorm:"column:task_id;type:char(32);not null;uniqueIndex:uniq_multi_grid_tile,priority:1;index:idx_multi_grid_tiles_task_index,priority:1"`
	TileIndex    int             `gorm:"column:tile_index;not null;uniqueIndex:uniq_multi_grid_tile,priority:2;index:idx_multi_grid_tiles_task_index,priority:2"`
	RowIndex     int             `gorm:"column:row_index;not null"`
	ColIndex     int             `gorm:"column:col_index;not null"`
	CropBox      json.RawMessage `gorm:"column:crop_box;type:json"`
	TileImageURL string          `gorm:"column:tile_image_url;type:varchar(1024);not null"`
	Status       string          `gorm:"column:status;type:varchar(20);not null;default:'completed'"`
	Width        int             `gorm:"column:width;not null;default:0"`
	Height       int             `gorm:"column:height;not null;default:0"`
}

func (MultiGridTile) TableName() string {
	return "multi_grid_tiles"
}

func (MultiGridTile) TableComment() string {
	return "多宫格切片表"
}

type EditedImage struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	StoryboardID       string          `gorm:"column:storyboard_id;type:char(32);not null;index:idx_edited_images_storyboard_status,priority:1"`
	MultiGridTaskID    *string         `gorm:"column:multi_grid_task_id;type:char(32)"`
	MultiGridTileID    *string         `gorm:"column:multi_grid_tile_id;type:char(32);index"`
	SourceStageType    string          `gorm:"column:source_stage_type;type:varchar(20);not null;default:'multi_grid_image'"`
	SourceImageURL     string          `gorm:"column:source_image_url;type:varchar(1024);not null"`
	EditedImageURL     string          `gorm:"column:edited_image_url;type:varchar(1024);not null"`
	PromptUsed         string          `gorm:"column:prompt_used;type:text;not null"`
	GenerationParams   json.RawMessage `gorm:"column:generation_params;type:json"`
	GenerationMetadata json.RawMessage `gorm:"column:generation_metadata;type:json"`
	ModelProviderID    *string         `gorm:"column:model_provider_id;type:char(32)"`
	Status             string          `gorm:"column:status;type:varchar(20);not null;default:'completed';index:idx_edited_images_storyboard_status,priority:2"`
	RetryCount         int             `gorm:"column:retry_count;not null;default:0"`
	Width              int             `gorm:"column:width;not null;default:0"`
	Height             int             `gorm:"column:height;not null;default:0"`
}

func (EditedImage) TableName() string {
	return "edited_images"
}

func (EditedImage) TableComment() string {
	return "图片编辑结果表"
}
