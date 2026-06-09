package router

import (
	"strings"
	"videoBackend/internal/bootstrap"
	"videoBackend/internal/http/handler"
	"videoBackend/internal/storage"

	"github.com/gin-gonic/gin"
)

func New(app *bootstrap.Application) *gin.Engine {
	handler.StartVideoTaskWatcher(app)

	if app.Config.App.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	_ = engine.SetTrustedProxies(nil)

	mediaURL := strings.TrimRight(app.Config.Storage.MediaURL, "/")
	storageURL := strings.TrimRight(app.Config.Storage.StorageURL, "/")
	if mediaURL != "" {
		engine.Static(mediaURL, storage.MediaRoot(app.Config))
	}
	if storageURL != "" {
		engine.Static(storageURL, storage.StorageRoot(app.Config))
	}

	api := engine.Group("/api/v1")
	{
		api.GET("/health", handler.Health(app))

		models := api.Group("/models")
		{
			models.GET("/providers", handler.ListModelProviders(app))
			models.GET("/providers/:id", handler.GetModelProvider(app))
			models.POST("/providers", handler.CreateModelProvider(app))
			models.PUT("/providers/:id", handler.UpdateModelProvider(app))
			models.DELETE("/providers/:id", handler.DeleteModelProvider(app))
			models.GET("/usage-logs", handler.ListModelUsageLogs(app))
		}

		projects := api.Group("/projects")
		{
			projects.GET("/series", handler.ListSeries(app))
			projects.POST("/series", handler.CreateSeries(app))
			projects.GET("/series/:id", handler.GetSeries(app))
			projects.PATCH("/series/:id/", handler.UpdateSeries(app))
			projects.GET("/projects", handler.ListProjects(app))
			projects.POST("/projects", handler.CreateProject(app))
			projects.GET("/projects/:id", handler.GetProject(app))
			projects.GET("/projects/:id/stages", handler.ListProjectStages(app))
			projects.GET("/projects/:id/available_assets", handler.ListAvailableAssets(app))
			projects.PATCH("/projects/:id/", handler.UpdateProject(app))
			projects.PATCH("/projects/:id/update_stage_data/", handler.UpdateStageData(app))
		}

		promptRoutes := api.Group("/prompts")
		{
			promptRoutes.GET("/variables", handler.ListGlobalVariables(app))
			promptRoutes.GET("/variables/groups", handler.ListGlobalVariableGroups(app))
			promptRoutes.GET("/variables/for_template", handler.GlobalVariablesForTemplate(app))
			promptRoutes.POST("/variables/validate_key", handler.ValidateGlobalVariableKey(app))
			promptRoutes.POST("/variables", handler.CreateGlobalVariable(app))
			promptRoutes.GET("/variables/:id", handler.GetGlobalVariable(app))
			promptRoutes.PUT("/variables/:id", handler.UpdateGlobalVariable(app))
			promptRoutes.PATCH("/variables/:id", handler.UpdateGlobalVariable(app))
			promptRoutes.DELETE("/variables/:id", handler.DeleteGlobalVariable(app))
		}

		agent := api.Group("/agent")
		{
			agent.GET("/models", handler.AgentModels(app))
			agent.POST("/session/init", handler.AgentSessionInit(app))
		}

		ai := api.Group("/ai")
		{
			ai.POST("/videos/generations", handler.GenerateVideoProxy(app))
			ai.GET("/videos/tasks/:task_id", handler.GetVideoTaskStatusProxy(app))
		}

		settings := api.Group("/settings")
		{
			settings.GET("/video-provider", handler.GetVideoProviderSetting(app))
			settings.PUT("/video-provider", handler.UpdateVideoProviderSetting(app))
		}

		contentRoutes := api.Group("/content")
		{
			contentRoutes.GET("/storage/image", handler.ListStorageImages(app))
			contentRoutes.GET("/storage/image/*filepath", handler.GetStorageImage(app))
			contentRoutes.GET("/storage/video/*filepath", handler.GetStorageVideo(app))
		}
	}

	return engine
}
