package prompts

import (
	"encoding/json"
	"time"
	"videoBackend/internal/domain/shared"
)

type PromptTemplateSet struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	Name        string `gorm:"column:name;type:varchar(255);not null"`
	Description string `gorm:"column:description;type:text;not null"`
	IsActive    bool   `gorm:"column:is_active;not null;default:true;index:idx_prompt_template_sets_active_default,priority:1"`
	IsDefault   bool   `gorm:"column:is_default;not null;default:false;index:idx_prompt_template_sets_active_default,priority:2"`
	CreatedByID uint   `gorm:"column:created_by_id;not null"`
}

func (PromptTemplateSet) TableName() string {
	return "prompt_template_sets"
}

func (PromptTemplateSet) TableComment() string {
	return "提示词模板集表"
}

type PromptTemplate struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	TemplateSetID   string          `gorm:"column:template_set_id;type:char(32);not null;index:idx_prompt_templates_set_stage_active,priority:1;uniqueIndex:uniq_active_template_per_stage,priority:1"`
	StageType       string          `gorm:"column:stage_type;type:varchar(20);not null;index:idx_prompt_templates_set_stage_active,priority:2;uniqueIndex:uniq_active_template_per_stage,priority:2"`
	TemplateContent string          `gorm:"column:template_content;type:text;not null"`
	Variables       json.RawMessage `gorm:"column:variables;type:json"`
	Version         int             `gorm:"column:version;not null;default:1"`
	IsActive        bool            `gorm:"column:is_active;not null;default:true;index:idx_prompt_templates_set_stage_active,priority:3;uniqueIndex:uniq_active_template_per_stage,priority:3"`
	ModelProviderID *string         `gorm:"column:model_provider_id;type:char(32)"`
	ClientParams    json.RawMessage `gorm:"column:client_params;type:json"`
}

func (PromptTemplate) TableName() string {
	return "prompt_templates"
}

func (PromptTemplate) TableComment() string {
	return "提示词模板表"
}

type GlobalVariable struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	Key          string  `gorm:"column:key;type:varchar(100);not null;index;uniqueIndex:uniq_global_variable_key_owner_scope,priority:1"`
	Value        string  `gorm:"column:value;type:text;not null"`
	ImageFile    *string `gorm:"column:image_file;type:varchar(100)"`
	VariableType string  `gorm:"column:variable_type;type:varchar(20);not null;default:'string'"`
	Scope        string  `gorm:"column:scope;type:varchar(20);not null;default:'user';index:idx_global_variables_scope_active,priority:1;uniqueIndex:uniq_global_variable_key_owner_scope,priority:3"`
	Group        string  `gorm:"column:group;type:varchar(100);not null;default:'';index:idx_global_variables_group_active,priority:1"`
	Description  string  `gorm:"column:description;type:text;not null"`
	IsActive     bool    `gorm:"column:is_active;not null;default:true;index:idx_global_variables_scope_active,priority:2;index:idx_global_variables_created_by_active,priority:2;index:idx_global_variables_group_active,priority:2"`
	CreatedByID  uint    `gorm:"column:created_by_id;not null;index:idx_global_variables_created_by_active,priority:1;uniqueIndex:uniq_global_variable_key_owner_scope,priority:2"`
}

func (GlobalVariable) TableName() string {
	return "global_variables"
}

func (GlobalVariable) TableComment() string {
	return "全局变量表"
}

type PromptDebugSession struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	PromptTemplateID       string          `gorm:"column:prompt_template_id;type:char(32);not null;index:idx_prompt_debug_sessions_template_updated"`
	TemplateSetID          string          `gorm:"column:template_set_id;type:char(32);not null"`
	Name                   string          `gorm:"column:name;type:varchar(255);not null"`
	StageType              string          `gorm:"column:stage_type;type:varchar(20);not null;index:idx_prompt_debug_sessions_creator_stage"`
	DraftTemplateContent   string          `gorm:"column:draft_template_content;type:text;not null"`
	DraftVariables         json.RawMessage `gorm:"column:draft_variables;type:json"`
	DraftClientParams      json.RawMessage `gorm:"column:draft_client_params;type:json"`
	ModelProviderID        *string         `gorm:"column:model_provider_id;type:char(32)"`
	LatestVariableValues   json.RawMessage `gorm:"column:latest_variable_values;type:json"`
	LatestInputPayload     json.RawMessage `gorm:"column:latest_input_payload;type:json"`
	LatestSourceArtifactID *string         `gorm:"column:latest_source_artifact_id;type:char(32)"`
	LastRunAt              *time.Time      `gorm:"column:last_run_at"`
	CreatedByID            uint            `gorm:"column:created_by_id;not null;index:idx_prompt_debug_sessions_creator_stage,priority:1"`
}

func (PromptDebugSession) TableName() string {
	return "prompt_debug_sessions"
}

func (PromptDebugSession) TableComment() string {
	return "提示词调试会话表"
}

type PromptDebugRun struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	SessionID         string          `gorm:"column:session_id;type:char(32);not null;index:idx_prompt_debug_runs_session_created"`
	StageType         string          `gorm:"column:stage_type;type:varchar(20);not null;index:idx_prompt_debug_runs_stage_status,priority:1"`
	Status            string          `gorm:"column:status;type:varchar(20);not null;default:'pending';index:idx_prompt_debug_runs_stage_status,priority:2"`
	SourceArtifactID  *string         `gorm:"column:source_artifact_id;type:char(32)"`
	ModelProviderID   *string         `gorm:"column:model_provider_id;type:char(32)"`
	TemplateSnapshot  string          `gorm:"column:template_snapshot;type:text;not null"`
	VariableValues    json.RawMessage `gorm:"column:variable_values;type:json"`
	InputPayload      json.RawMessage `gorm:"column:input_payload;type:json"`
	ResolvedVariables json.RawMessage `gorm:"column:resolved_variables;type:json"`
	RenderedPrompt    string          `gorm:"column:rendered_prompt;type:text;not null"`
	RawResponse       json.RawMessage `gorm:"column:raw_response;type:json"`
	ParsedOutput      json.RawMessage `gorm:"column:parsed_output;type:json"`
	LatencyMS         int             `gorm:"column:latency_ms;not null;default:0"`
	ErrorMessage      string          `gorm:"column:error_message;type:text;not null"`
}

func (PromptDebugRun) TableName() string {
	return "prompt_debug_runs"
}

func (PromptDebugRun) TableComment() string {
	return "提示词调试运行表"
}

type PromptDebugArtifact struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	RunID            string          `gorm:"column:run_id;type:char(32);not null;index:idx_prompt_debug_artifacts_run_sequence,priority:1"`
	SourceArtifactID *string         `gorm:"column:source_artifact_id;type:char(32)"`
	ArtifactType     string          `gorm:"column:artifact_type;type:varchar(30);not null;index:idx_prompt_debug_artifacts_stage_type,priority:2;index:idx_prompt_debug_artifacts_creator_type,priority:2"`
	StageType        string          `gorm:"column:stage_type;type:varchar(20);not null;index:idx_prompt_debug_artifacts_stage_type,priority:1"`
	Name             string          `gorm:"column:name;type:varchar(255);not null"`
	SequenceNumber   *int            `gorm:"column:sequence_number;index:idx_prompt_debug_artifacts_run_sequence,priority:2"`
	Content          json.RawMessage `gorm:"column:content;type:json"`
	PreviewText      string          `gorm:"column:preview_text;type:text;not null"`
	PreviewImageURL  string          `gorm:"column:preview_image_url;type:varchar(1024);not null"`
	PreviewVideoURL  string          `gorm:"column:preview_video_url;type:varchar(1024);not null"`
	IsPinned         bool            `gorm:"column:is_pinned;not null;default:false"`
	CreatedByID      uint            `gorm:"column:created_by_id;not null;index:idx_prompt_debug_artifacts_creator_type,priority:1"`
}

func (PromptDebugArtifact) TableName() string {
	return "prompt_debug_artifacts"
}

func (PromptDebugArtifact) TableComment() string {
	return "提示词调试产物表"
}
