package database

import (
	"videoBackend/internal/domain/content"
	modeldomain "videoBackend/internal/domain/models"
	"videoBackend/internal/domain/projects"
	"videoBackend/internal/domain/prompts"
	"videoBackend/internal/domain/settings"
	"videoBackend/internal/domain/users"
)

func RegisteredModels() []interface{} {
	return []interface{}{
		&users.User{},
		&modeldomain.ModelProvider{},
		&modeldomain.ModelUsageLog{},
		&prompts.PromptTemplateSet{},
		&prompts.PromptTemplate{},
		&prompts.GlobalVariable{},
		&projects.Series{},
		&projects.Project{},
		&projects.ProjectStage{},
		&projects.ProjectModelConfig{},
		&projects.ProjectModelConfigRewriteProvider{},
		&projects.ProjectModelConfigStoryboardProvider{},
		&projects.ProjectModelConfigImageProvider{},
		&projects.ProjectModelConfigCameraProvider{},
		&projects.ProjectModelConfigVideoProvider{},
		&projects.EpisodeTaskQueue{},
		&projects.ProjectAssetBinding{},
		&content.ContentRewrite{},
		&content.Storyboard{},
		&content.GeneratedImage{},
		&content.CameraMovement{},
		&content.GeneratedVideo{},
		&content.MultiGridImageTask{},
		&content.MultiGridTile{},
		&content.EditedImage{},
		&settings.VideoProviderSetting{},
	}
}
