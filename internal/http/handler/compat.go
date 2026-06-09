package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"videoBackend/internal/bootstrap"
	"videoBackend/internal/domain/content"
	modeldomain "videoBackend/internal/domain/models"
	"videoBackend/internal/domain/projects"
	"videoBackend/internal/domain/prompts"
	"videoBackend/internal/domain/users"
	"videoBackend/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

var projectStatusDisplay = map[string]string{
	"draft":      "草稿",
	"queued":     "等待中",
	"processing": "处理中",
	"completed":  "已完成",
	"failed":     "失败",
	"paused":     "已暂停",
}

var stageTypeDisplay = map[string]string{
	"rewrite":          "剧本精修",
	"asset_extraction": "资产提取",
	"storyboard":       "分镜生成",
	"image_generation": "文生图",
	"multi_grid_image": "多宫格图片",
	"camera_movement":  "运镜生成",
	"video_generation": "图生视频",
	"image_edit":       "图片编辑",
}

var stageStatusDisplay = map[string]string{
	"pending":    "待处理",
	"processing": "处理中",
	"completed":  "已完成",
	"failed":     "失败",
	"skipped":    "已跳过",
}

var variableTypeDisplay = map[string]string{
	"string":  "字符串",
	"number":  "数字",
	"boolean": "布尔值",
	"json":    "JSON对象",
	"image":   "图片",
}

var scopeDisplay = map[string]string{
	"system": "系统级",
	"user":   "用户级",
}

func ListSeries(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var seriesList []projects.Series
		if err := app.DB.Order("created_at desc").Find(&seriesList).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload := make([]gin.H, 0, len(seriesList))
		for _, item := range seriesList {
			serialized, err := serializeSeriesListItem(app, item)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			payload = append(payload, serialized)
		}

		c.JSON(http.StatusOK, payload)
	}
}

func GetSeries(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var seriesItem projects.Series
		if err := app.DB.First(&seriesItem, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload, err := serializeSeriesDetail(app, seriesItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, payload)
	}
}

func CreateSeries(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := requestJSONBody(c)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
			return
		}

		seriesItem := projects.Series{
			Description: "",
		}

		if value, exists := body["name"]; exists && value != nil {
			seriesItem.Name = strings.TrimSpace(fmt.Sprint(value))
		}
		if value, exists := body["description"]; exists && value != nil {
			seriesItem.Description = strings.TrimSpace(fmt.Sprint(value))
		}

		if value, exists := body["user"]; exists && value != nil {
			parsed, err := coerceInt(value)
			if err != nil || parsed <= 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "user must be a positive integer"})
				return
			}
			seriesItem.UserID = uint(parsed)
		}
		if seriesItem.UserID == 0 {
			if value, exists := body["user_id"]; exists && value != nil {
				parsed, err := coerceInt(value)
				if err != nil || parsed <= 0 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "user_id must be a positive integer"})
					return
				}
				seriesItem.UserID = uint(parsed)
			}
		}

		if strings.TrimSpace(seriesItem.Name) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}
		if seriesItem.UserID == 0 {
			seriesItem.UserID = 1
		}

		if err := app.DB.Create(&seriesItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload, err := serializeSeriesDetail(app, seriesItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, payload)
	}
}

func UpdateSeries(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var seriesItem projects.Series
		if err := app.DB.First(&seriesItem, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		body, ok := requestJSONBody(c)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
			return
		}

		if value, exists := body["name"]; exists && value != nil {
			seriesItem.Name = strings.TrimSpace(fmt.Sprint(value))
		}
		if value, exists := body["description"]; exists && value != nil {
			seriesItem.Description = strings.TrimSpace(fmt.Sprint(value))
		}

		if strings.TrimSpace(seriesItem.Name) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}

		if err := app.DB.Save(&seriesItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload, err := serializeSeriesDetail(app, seriesItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, payload)
	}
}

func ListProjects(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := app.DB.Model(&projects.Project{})

		if seriesID := strings.TrimSpace(c.Query("series")); seriesID != "" {
			query = query.Where("series_id = ?", normalizeUUID(seriesID))
		}
		if seriesID := strings.TrimSpace(c.Query("series_id")); seriesID != "" {
			query = query.Where("series_id = ?", normalizeUUID(seriesID))
		}

		var projectList []projects.Project
		if err := query.Order("created_at desc").Find(&projectList).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload := make([]gin.H, 0, len(projectList))
		for _, item := range projectList {
			serialized, err := serializeProjectListItem(app, item)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			payload = append(payload, serialized)
		}

		c.JSON(http.StatusOK, payload)
	}
}

func GetProject(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var projectItem projects.Project
		if err := app.DB.First(&projectItem, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload, err := serializeProjectDetail(app, projectItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, payload)
	}
}

func CreateProject(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := requestJSONBody(c)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
			return
		}

		projectItem, statusCode, err := buildProjectFromBody(app, body)
		if err != nil {
			c.JSON(statusCode, gin.H{"error": err.Error()})
			return
		}

		err = app.DB.Transaction(func(tx *gorm.DB) error {
			if projectItem.SeriesID != nil && projectItem.EpisodeNumber != nil {
				var existing projects.Project
				if err := tx.First(
					&existing,
					"series_id = ? AND episode_number = ?",
					*projectItem.SeriesID,
					*projectItem.EpisodeNumber,
				).Error; err == nil {
					return fmt.Errorf("作品内已存在第%d集", *projectItem.EpisodeNumber)
				} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}
			}

			if err := tx.Create(&projectItem).Error; err != nil {
				return err
			}
			return initializeProjectResources(tx, projectItem)
		})
		if err != nil {
			if strings.Contains(err.Error(), "作品内已存在第") || isDuplicateConstraintError(err) {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload, err := serializeProjectDetail(app, projectItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, payload)
	}
}

func ListProjectStages(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var projectItem projects.Project
		if err := app.DB.First(&projectItem, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var stages []projects.ProjectStage
		if err := app.DB.Where("project_id = ?", projectItem.ID).Order("created_at asc").Find(&stages).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload := make([]gin.H, 0, len(stages))
		for _, stage := range stages {
			serialized, err := serializeProjectStage(app, projectItem, stage)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			payload = append(payload, serialized)
		}

		c.JSON(http.StatusOK, payload)
	}
}

func UpdateProject(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var projectItem projects.Project
		if err := app.DB.First(&projectItem, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		body, ok := requestJSONBody(c)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
			return
		}

		if value, exists := body["name"]; exists && value != nil {
			projectItem.Name = strings.TrimSpace(fmt.Sprint(value))
		}
		if value, exists := body["description"]; exists && value != nil {
			projectItem.Description = fmt.Sprint(value)
		}
		if value, exists := body["original_topic"]; exists && value != nil {
			projectItem.OriginalTopic = fmt.Sprint(value)
		}
		if value, exists := body["episode_title"]; exists && value != nil {
			projectItem.EpisodeTitle = strings.TrimSpace(fmt.Sprint(value))
		}
		if value, exists := body["status"]; exists && value != nil {
			projectItem.Status = strings.TrimSpace(fmt.Sprint(value))
		}
		if value, exists := body["sort_order"]; exists && value != nil {
			if parsed, err := coerceInt(value); err == nil {
				projectItem.SortOrder = parsed
			}
		}
		if value, exists := body["episode_number"]; exists && value != nil {
			if parsed, err := coerceInt(value); err == nil {
				projectItem.EpisodeNumber = &parsed
			}
		}
		if value, exists := body["series"]; exists {
			seriesID := strings.TrimSpace(fmt.Sprint(value))
			if seriesID == "" || seriesID == "<nil>" {
				projectItem.SeriesID = nil
			} else {
				normalized := normalizeUUID(seriesID)
				projectItem.SeriesID = &normalized
			}
		}

		if err := app.DB.Save(&projectItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload, err := serializeProjectDetail(app, projectItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, payload)
	}
}

func UpdateStageData(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var projectItem projects.Project
		if err := app.DB.First(&projectItem, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		body, ok := requestJSONBody(c)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
			return
		}

		stageName := strings.TrimSpace(fmt.Sprint(body["stage_name"]))
		if stageName == "" || stageName == "<nil>" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "stage_name is required"})
			return
		}

		var stage projects.ProjectStage
		err := app.DB.First(&stage, "project_id = ? AND stage_type = ?", projectItem.ID, stageName).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			stage = projects.ProjectStage{
				ProjectID:    projectItem.ID,
				StageType:    stageName,
				Status:       "pending",
				ErrorMessage: "",
			}
		}

		if value, exists := body["status"]; exists && value != nil {
			stage.Status = strings.TrimSpace(fmt.Sprint(value))
		}
		if value, exists := body["retry_count"]; exists && value != nil {
			if parsed, parseErr := coerceInt(value); parseErr == nil {
				stage.RetryCount = parsed
			}
		}
		if value, exists := body["max_retries"]; exists && value != nil {
			if parsed, parseErr := coerceInt(value); parseErr == nil {
				stage.MaxRetries = parsed
			}
		}
		if value, exists := body["error_message"]; exists && value != nil {
			stage.ErrorMessage = fmt.Sprint(value)
		}
		if value, exists := body["input_data"]; exists {
			encoded, marshalErr := json.Marshal(value)
			if marshalErr != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input_data"})
				return
			}
			stage.InputData = encoded
		}
		if value, exists := body["output_data"]; exists {
			encoded, marshalErr := json.Marshal(value)
			if marshalErr != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid output_data"})
				return
			}
			stage.OutputData = encoded
		}

		if stage.MaxRetries == 0 {
			stage.MaxRetries = 3
		}
		if stage.Status == "" {
			stage.Status = "pending"
		}

		if err := app.DB.Save(&stage).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		serializedStage, err := serializeProjectStage(app, projectItem, stage)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"stage": serializedStage})
	}
}

func ListAvailableAssets(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var projectItem projects.Project
		if err := app.DB.First(&projectItem, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var assets []prompts.GlobalVariable
		if err := app.DB.Where("is_active = ?", true).Order("`group` asc").Order("`key` asc").Find(&assets).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var bindings []projects.ProjectAssetBinding
		if err := app.DB.Where("project_id = ?", projectItem.ID).Find(&bindings).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		bound := make(map[string]struct{}, len(bindings))
		for _, item := range bindings {
			bound[item.AssetID] = struct{}{}
		}

		results := make([]gin.H, 0, len(assets))
		for _, asset := range assets {
			entry := serializeGlobalVariableListItem(app, asset)
			_, ok := bound[asset.ID]
			entry["is_bound"] = ok
			results = append(results, entry)
		}

		c.JSON(http.StatusOK, gin.H{
			"results": results,
			"count":   len(results),
		})
	}
}

func ListGlobalVariables(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := app.DB.Model(&prompts.GlobalVariable{})

		if search := strings.TrimSpace(c.Query("search")); search != "" {
			like := "%" + search + "%"
			query = query.Where("`key` LIKE ? OR description LIKE ?", like, like)
		}
		if scope := strings.TrimSpace(c.Query("scope")); scope != "" {
			query = query.Where("scope = ?", scope)
		}
		if group := strings.TrimSpace(c.Query("group")); group != "" {
			query = query.Where("`group` = ?", group)
		}
		if variableType := strings.TrimSpace(c.Query("variable_type")); variableType != "" {
			query = query.Where("variable_type = ?", variableType)
		}
		if raw := strings.TrimSpace(c.Query("is_active")); raw != "" {
			isActive := raw == "1" || strings.EqualFold(raw, "true")
			query = query.Where("is_active = ?", isActive)
		}

		var items []prompts.GlobalVariable
		if err := query.Order("`group` asc").Order("`key` asc").Find(&items).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		payload := make([]gin.H, 0, len(items))
		for _, item := range items {
			payload = append(payload, serializeGlobalVariableListItem(app, item))
		}

		c.JSON(http.StatusOK, payload)
	}
}

func GetGlobalVariable(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var item prompts.GlobalVariable
		if err := app.DB.First(&item, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, serializeGlobalVariableListItem(app, item))
	}
}

func CreateGlobalVariable(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		item, err := bindGlobalVariable(app, c, prompts.GlobalVariable{})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		item.ID = newCompactID()
		item.CreatedByID = 1
		if err := app.DB.Create(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, serializeGlobalVariableListItem(app, item))
	}
}

func UpdateGlobalVariable(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var item prompts.GlobalVariable
		if err := app.DB.First(&item, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		updated, err := bindGlobalVariable(app, c, item)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := app.DB.Save(&updated).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, serializeGlobalVariableListItem(app, updated))
	}
}

func DeleteGlobalVariable(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := app.DB.Delete(&prompts.GlobalVariable{}, "id = ?", normalizeUUID(c.Param("id"))).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"deleted": true})
	}
}

func bindGlobalVariable(app *bootstrap.Application, c *gin.Context, item prompts.GlobalVariable) (prompts.GlobalVariable, error) {
	if key, ok := postFormValue(c, "key"); ok {
		item.Key = strings.TrimSpace(key)
	}
	if value, ok := postFormValue(c, "value"); ok {
		item.Value = value
	}
	if variableType, ok := postFormValue(c, "variable_type"); ok {
		item.VariableType = strings.TrimSpace(variableType)
	}
	if scope, ok := postFormValue(c, "scope"); ok {
		item.Scope = strings.TrimSpace(scope)
	}
	if group, ok := postFormValue(c, "group"); ok {
		item.Group = strings.TrimSpace(group)
	}
	if description, ok := postFormValue(c, "description"); ok {
		item.Description = description
	}
	if raw, ok := postFormValue(c, "is_active"); ok {
		item.IsActive = raw == "1" || strings.EqualFold(raw, "true") || strings.EqualFold(raw, "on")
	}

	if strings.TrimSpace(item.Key) == "" {
		return item, fmt.Errorf("key is required")
	}
	if strings.TrimSpace(item.VariableType) == "" {
		item.VariableType = "string"
	}
	if strings.TrimSpace(item.Scope) == "" {
		item.Scope = "user"
	}
	if item.CreatedByID == 0 {
		item.CreatedByID = 1
	}

	file, err := c.FormFile("image_file")
	if err == nil && file != nil {
		relativePath, saveErr := saveGlobalVariableImage(app, c, file)
		if saveErr != nil {
			return item, saveErr
		}
		item.ImageFile = &relativePath
	} else if err != nil && !errors.Is(err, http.ErrMissingFile) {
		return item, err
	}

	return item, nil
}

func postFormValue(c *gin.Context, key string) (string, bool) {
	if value, ok := c.GetPostForm(key); ok {
		return value, true
	}

	body, ok := requestJSONBody(c)
	if !ok {
		return "", false
	}
	value, exists := body[key]
	if !exists || value == nil {
		return "", false
	}
	switch typed := value.(type) {
	case string:
		return typed, true
	case bool:
		if typed {
			return "true", true
		}
		return "false", true
	default:
		return fmt.Sprint(typed), true
	}
}

func requestJSONBody(c *gin.Context) (map[string]interface{}, bool) {
	if cached, ok := c.Get("compat.globalVariableJSONBody"); ok {
		if body, castOK := cached.(map[string]interface{}); castOK {
			return body, true
		}
		return nil, false
	}

	contentType := strings.ToLower(strings.TrimSpace(c.ContentType()))
	if !strings.Contains(contentType, "json") {
		return nil, false
	}

	var body map[string]interface{}
	if err := c.ShouldBindBodyWith(&body, binding.JSON); err != nil {
		return nil, false
	}
	c.Set("compat.globalVariableJSONBody", body)
	return body, true
}

func saveGlobalVariableImage(app *bootstrap.Application, c *gin.Context, file *multipart.FileHeader) (string, error) {
	now := time.Now()
	relativeDir := filepath.Join("assets", "images", now.Format("2006"), now.Format("01"))
	targetDir := filepath.Join(storage.MediaRoot(app.Config), relativeDir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return "", err
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ext = ".png"
	}
	filename := fmt.Sprintf("asset_%s_%s%s", now.Format("20060102150405"), randomHex(6), ext)
	targetPath := filepath.Join(targetDir, filename)
	if err := c.SaveUploadedFile(file, targetPath); err != nil {
		return "", err
	}

	return filepath.ToSlash(filepath.Join(relativeDir, filename)), nil
}

func newCompactID() string {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Sprintf("%d%s", time.Now().UnixNano(), randomHex(3))
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	return hex.EncodeToString(raw)
}

func randomHex(length int) string {
	if length <= 0 {
		return ""
	}
	raw := make([]byte, length)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(raw)
}

func ListGlobalVariableGroups(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var groups []string
		if err := app.DB.Model(&prompts.GlobalVariable{}).
			Where("`group` <> ''").
			Distinct().
			Order("`group` asc").
			Pluck("`group`", &groups).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"groups": groups})
	}
}

func ValidateGlobalVariableKey(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		key, ok := postFormValue(c, "key")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"valid":   false,
				"message": "key is required",
			})
			return
		}

		scope, _ := postFormValue(c, "scope")
		scope = strings.TrimSpace(scope)
		if scope == "" {
			scope = "user"
		}

		var count int64
		if err := app.DB.Model(&prompts.GlobalVariable{}).
			Where("`key` = ? AND scope = ? AND created_by_id = ?", key, scope, 1).
			Count(&count).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if count > 0 {
			c.JSON(http.StatusOK, gin.H{
				"valid":   false,
				"message": "key already exists",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"valid":   true,
			"message": "ok",
		})
	}
}

func GlobalVariablesForTemplate(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		includeSystem := !strings.EqualFold(strings.TrimSpace(c.DefaultQuery("include_system", "true")), "false")

		query := app.DB.Model(&prompts.GlobalVariable{}).Where("is_active = ?", true)
		if includeSystem {
			query = query.Where("scope in ?", []string{"system", "user"})
		} else {
			query = query.Where("scope = ?", "user")
		}

		var items []prompts.GlobalVariable
		if err := query.Order("`group` asc").Order("`key` asc").Find(&items).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		values := make(map[string]interface{}, len(items))
		for _, item := range items {
			values[item.Key] = typedVariableValue(app, item)
		}

		c.JSON(http.StatusOK, gin.H{
			"variables": values,
			"count":     len(values),
		})
	}
}

func AgentModels(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var providers []modeldomain.ModelProvider
		if err := app.DB.Where("is_active = ?", true).Order("priority desc").Order("created_at desc").Find(&providers).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		models := make([]gin.H, 0, len(providers))
		for _, item := range providers {
			models = append(models, gin.H{
				"id":            formatUUID(item.ID),
				"name":          item.Name,
				"provider_type": item.ProviderType,
				"model_name":    item.ModelName,
				"is_active":     item.IsActive,
				"priority":      item.Priority,
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"models": models,
			"items":  models,
			"count":  len(models),
			"default_model": gin.H{
				"provider_id": app.Config.Agent.ModelProviderID,
				"model_id":    app.Config.Agent.ModelID,
				"variant":     app.Config.Agent.ModelVariant,
			},
		})
	}
}

func AgentSessionInit(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"ok":                    true,
			"enabled":               false,
			"session_id":            "local",
			"server_base_url":       app.Config.Agent.ServerBaseURL,
			"username":              app.Config.Agent.ServerUsername,
			"model_provider_id":     app.Config.Agent.ModelProviderID,
			"model_id":              app.Config.Agent.ModelID,
			"model_variant":         app.Config.Agent.ModelVariant,
			"remote_agent_name":     app.Config.Agent.RemoteAgentName,
			"managed_provider_name": app.Config.Agent.ManagedProviderPrefix,
			"default_provider_npm":  app.Config.Agent.DefaultProviderNPM,
			"show_free_models":      app.Config.Agent.ShowFreeModels,
			"message":               "agent endpoint is running in compatibility mode",
		})
	}
}

func ListStorageImages(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		imageRoot := storage.ImageRoot(app.Config)
		info, err := os.Stat(imageRoot)
		if err != nil || !info.IsDir() {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "图片目录不存在",
				"data":    []gin.H{},
			})
			return
		}

		type imageInfo struct {
			Name         string  `json:"name"`
			Path         string  `json:"path"`
			Size         int64   `json:"size"`
			ModifiedTime float64 `json:"modified_time"`
			URL          string  `json:"url"`
		}

		items := make([]imageInfo, 0)
		_ = filepath.WalkDir(imageRoot, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() {
				return nil
			}

			ext := strings.ToLower(filepath.Ext(d.Name()))
			switch ext {
			case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg":
			default:
				return nil
			}

			stat, statErr := os.Stat(path)
			if statErr != nil {
				return nil
			}

			relative, relErr := filepath.Rel(imageRoot, path)
			if relErr != nil {
				return nil
			}

			relative = filepath.ToSlash(relative)
			items = append(items, imageInfo{
				Name:         d.Name(),
				Path:         relative,
				Size:         stat.Size(),
				ModifiedTime: float64(stat.ModTime().Unix()),
				URL:          "/api/v1/content/storage/image/" + relative,
			})
			return nil
		})

		sort.Slice(items, func(i, j int) bool {
			return items[i].ModifiedTime > items[j].ModifiedTime
		})

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "获取图片列表成功",
			"data":    items,
			"total":   len(items),
		})
	}
}

func GetStorageImage(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		serveStorageFile(c, storage.ImageRoot(app.Config), strings.TrimPrefix(c.Param("filepath"), "/"))
	}
}

func GetStorageVideo(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		serveStorageFile(c, storage.VideoRoot(app.Config), strings.TrimPrefix(c.Param("filepath"), "/"))
	}
}

func serializeSeriesListItem(app *bootstrap.Application, item projects.Series) (gin.H, error) {
	episodesCount, err := countProjects(app.DB, item.ID, "")
	if err != nil {
		return nil, err
	}
	completedCount, err := countProjects(app.DB, item.ID, "completed")
	if err != nil {
		return nil, err
	}

	userName, err := lookupUsername(app.DB, item.UserID)
	if err != nil {
		return nil, err
	}

	return gin.H{
		"id":                       formatUUID(item.ID),
		"name":                     item.Name,
		"description":              item.Description,
		"user":                     item.UserID,
		"user_name":                userName,
		"episodes_count":           episodesCount,
		"completed_episodes_count": completedCount,
		"created_at":               item.CreatedAt,
		"updated_at":               item.UpdatedAt,
	}, nil
}

func serializeSeriesDetail(app *bootstrap.Application, item projects.Series) (gin.H, error) {
	payload, err := serializeSeriesListItem(app, item)
	if err != nil {
		return nil, err
	}

	var episodes []projects.Project
	if err := app.DB.Where("series_id = ?", item.ID).
		Order("sort_order asc").
		Order("episode_number asc").
		Order("created_at asc").
		Find(&episodes).Error; err != nil {
		return nil, err
	}

	serializedEpisodes := make([]gin.H, 0, len(episodes))
	for _, episode := range episodes {
		projectPayload, projectErr := serializeProjectListItem(app, episode)
		if projectErr != nil {
			return nil, projectErr
		}
		serializedEpisodes = append(serializedEpisodes, projectPayload)
	}

	payload["episodes"] = serializedEpisodes
	return payload, nil
}

func serializeProjectListItem(app *bootstrap.Application, item projects.Project) (gin.H, error) {
	userName, err := lookupUsername(app.DB, item.UserID)
	if err != nil {
		return nil, err
	}

	var promptSetName string
	if item.PromptTemplateSetID != nil {
		promptSetName, _ = lookupPromptTemplateSetName(app.DB, *item.PromptTemplateSetID)
	}

	var seriesName string
	if item.SeriesID != nil {
		seriesName, _ = lookupSeriesName(app.DB, *item.SeriesID)
	}

	var stagesCount int64
	if err := app.DB.Model(&projects.ProjectStage{}).Where("project_id = ?", item.ID).Count(&stagesCount).Error; err != nil {
		return nil, err
	}

	var completedStages int64
	if err := app.DB.Model(&projects.ProjectStage{}).Where("project_id = ? AND status = ?", item.ID, "completed").Count(&completedStages).Error; err != nil {
		return nil, err
	}

	queueStatus, queuePosition, err := lookupQueueInfo(app.DB, item)
	if err != nil {
		return nil, err
	}

	displayName := item.Name
	if strings.TrimSpace(item.EpisodeTitle) != "" {
		displayName = item.EpisodeTitle
	}

	return gin.H{
		"id":                     formatUUID(item.ID),
		"name":                   item.Name,
		"display_name":           displayName,
		"description":            item.Description,
		"original_topic":         item.OriginalTopic,
		"series":                 formatNullableUUID(item.SeriesID),
		"series_name":            seriesName,
		"episode_number":         item.EpisodeNumber,
		"episode_title":          item.EpisodeTitle,
		"sort_order":             item.SortOrder,
		"status":                 item.Status,
		"status_display":         displayValue(projectStatusDisplay, item.Status),
		"queue_status":           queueStatus,
		"queue_position":         queuePosition,
		"user":                   item.UserID,
		"user_name":              userName,
		"prompt_template_set":    formatNullableUUID(item.PromptTemplateSetID),
		"prompt_set_name":        promptSetName,
		"stages_count":           stagesCount,
		"completed_stages_count": completedStages,
		"created_at":             item.CreatedAt,
		"updated_at":             item.UpdatedAt,
		"completed_at":           item.CompletedAt,
	}, nil
}

func serializeProjectDetail(app *bootstrap.Application, item projects.Project) (gin.H, error) {
	payload, err := serializeProjectListItem(app, item)
	if err != nil {
		return nil, err
	}

	var stages []projects.ProjectStage
	if err := app.DB.Where("project_id = ?", item.ID).Order("created_at asc").Find(&stages).Error; err != nil {
		return nil, err
	}

	serializedStages := make([]gin.H, 0, len(stages))
	var failedStages int64
	for _, stage := range stages {
		stagePayload, stageErr := serializeProjectStage(app, item, stage)
		if stageErr != nil {
			return nil, stageErr
		}
		if stage.Status == "failed" {
			failedStages++
		}
		serializedStages = append(serializedStages, stagePayload)
	}

	modelConfig, err := serializeProjectModelConfig(app, item.ID)
	if err != nil {
		return nil, err
	}

	assetBindings, err := serializeProjectAssetBindings(app, item.ID)
	if err != nil {
		return nil, err
	}

	totalStages := len(stages)
	completedStages := 0
	for _, stage := range stages {
		if stage.Status == "completed" {
			completedStages++
		}
	}

	progress := 0.0
	if totalStages > 0 {
		progress = float64(completedStages) / float64(totalStages) * 100
	}

	payload["stages"] = serializedStages
	payload["model_config"] = modelConfig
	payload["asset_bindings"] = assetBindings
	payload["total_stages"] = totalStages
	payload["completed_stages"] = completedStages
	payload["failed_stages"] = failedStages
	payload["progress_percentage"] = mathRound(progress, 2)
	return payload, nil
}

func serializeProjectStage(app *bootstrap.Application, projectItem projects.Project, stage projects.ProjectStage) (gin.H, error) {
	domainData, err := resolveStageDomainData(app, projectItem, stage)
	if err != nil {
		return nil, err
	}

	outputData := normalizeStagePayload(app, stage.StageType, parseJSONValue(stage.OutputData, map[string]interface{}{}))

	return gin.H{
		"id":                 formatUUID(stage.ID),
		"project":            formatUUID(stage.ProjectID),
		"stage_type":         stage.StageType,
		"stage_type_display": displayValue(stageTypeDisplay, stage.StageType),
		"status":             stage.Status,
		"status_display":     displayValue(stageStatusDisplay, stage.Status),
		"input_data":         parseJSONValue(stage.InputData, map[string]interface{}{}),
		"output_data":        outputData,
		"retry_count":        stage.RetryCount,
		"max_retries":        stage.MaxRetries,
		"error_message":      stage.ErrorMessage,
		"started_at":         stage.StartedAt,
		"completed_at":       stage.CompletedAt,
		"created_at":         stage.CreatedAt,
		"domain_data":        domainData,
	}, nil
}

func resolveStageDomainData(app *bootstrap.Application, projectItem projects.Project, stage projects.ProjectStage) (interface{}, error) {
	fallback := normalizeStagePayload(app, stage.StageType, parseJSONValue(stage.OutputData, map[string]interface{}{}))

	switch stage.StageType {
	case "rewrite":
		var item content.ContentRewrite
		if err := app.DB.First(&item, "project_id = ?", projectItem.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fallback, nil
			}
			return nil, err
		}

		provider, err := lookupModelProvider(app.DB, item.ModelProviderID)
		if err != nil {
			return nil, err
		}

		return gin.H{
			"id":                  formatUUID(item.ID),
			"original_text":       item.OriginalText,
			"rewritten_text":      item.RewrittenText,
			"model_provider":      provider,
			"prompt_used":         item.PromptUsed,
			"generation_metadata": parseJSONValue(item.GenerationMetadata, map[string]interface{}{}),
			"created_at":          item.CreatedAt,
			"updated_at":          item.UpdatedAt,
		}, nil
	case "storyboard":
		var items []content.Storyboard
		if err := app.DB.Where("project_id = ?", projectItem.ID).Order("sequence_number asc").Find(&items).Error; err != nil {
			return nil, err
		}
		if len(items) == 0 {
			return fallback, nil
		}

		payload := make([]gin.H, 0, len(items))
		for _, item := range items {
			provider, err := lookupModelProvider(app.DB, item.ModelProviderID)
			if err != nil {
				return nil, err
			}
			payload = append(payload, gin.H{
				"id":                  formatUUID(item.ID),
				"sequence_number":     item.SequenceNumber,
				"scene_description":   item.SceneDescription,
				"narration_text":      item.NarrationText,
				"image_prompt":        item.ImagePrompt,
				"duration_seconds":    item.DurationSeconds,
				"model_provider":      provider,
				"prompt_used":         item.PromptUsed,
				"generation_metadata": parseJSONValue(item.GenerationMetadata, map[string]interface{}{}),
				"created_at":          item.CreatedAt,
				"updated_at":          item.UpdatedAt,
			})
		}
		return gin.H{"count": len(payload), "storyboards": payload}, nil
	default:
		return fallback, nil
	}
}

func normalizeStagePayload(app *bootstrap.Application, stageType string, value interface{}) interface{} {
	storage.NormalizeVideoStagePayloadInPlace(app.Config, stageType, value)
	return value
}

func serializeProjectModelConfig(app *bootstrap.Application, projectID string) (interface{}, error) {
	var cfg projects.ProjectModelConfig
	if err := app.DB.First(&cfg, "project_id = ?", projectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	rewriteProviders, err := loadConfigProviders(app.DB, "project_model_configs_rewrite_providers", cfg.ID)
	if err != nil {
		return nil, err
	}
	storyboardProviders, err := loadConfigProviders(app.DB, "project_model_configs_storyboard_providers", cfg.ID)
	if err != nil {
		return nil, err
	}
	imageProviders, err := loadConfigProviders(app.DB, "project_model_configs_image_providers", cfg.ID)
	if err != nil {
		return nil, err
	}
	cameraProviders, err := loadConfigProviders(app.DB, "project_model_configs_camera_providers", cfg.ID)
	if err != nil {
		return nil, err
	}
	videoProviders, err := loadConfigProviders(app.DB, "project_model_configs_video_providers", cfg.ID)
	if err != nil {
		return nil, err
	}

	return gin.H{
		"id":                         formatUUID(cfg.ID),
		"project":                    formatUUID(cfg.ProjectID),
		"load_balance_strategy":      cfg.LoadBalanceStrategy,
		"rewrite_providers":          providerIDs(rewriteProviders),
		"rewrite_providers_names":    providerNames(rewriteProviders),
		"storyboard_providers":       providerIDs(storyboardProviders),
		"storyboard_providers_names": providerNames(storyboardProviders),
		"image_providers":            providerIDs(imageProviders),
		"image_providers_names":      providerNames(imageProviders),
		"image_providers_detail":     serializeProviderDetails(imageProviders),
		"camera_providers":           providerIDs(cameraProviders),
		"camera_providers_names":     providerNames(cameraProviders),
		"video_providers":            providerIDs(videoProviders),
		"video_providers_names":      providerNames(videoProviders),
		"video_providers_detail":     serializeProviderDetails(videoProviders),
		"created_at":                 cfg.CreatedAt,
		"updated_at":                 cfg.UpdatedAt,
	}, nil
}

func serializeProjectAssetBindings(app *bootstrap.Application, projectID string) ([]gin.H, error) {
	var bindings []projects.ProjectAssetBinding
	if err := app.DB.Where("project_id = ?", projectID).Order("created_at asc").Find(&bindings).Error; err != nil {
		return nil, err
	}

	result := make([]gin.H, 0, len(bindings))
	for _, item := range bindings {
		var asset prompts.GlobalVariable
		if err := app.DB.First(&asset, "id = ?", item.AssetID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return nil, err
		}

		result = append(result, gin.H{
			"id":         formatUUID(item.ID),
			"project":    formatUUID(item.ProjectID),
			"asset":      serializeGlobalVariableListItem(app, asset),
			"asset_id":   formatUUID(item.AssetID),
			"created_at": item.CreatedAt,
			"updated_at": item.UpdatedAt,
		})
	}

	return result, nil
}

func buildProjectFromBody(app *bootstrap.Application, body map[string]interface{}) (projects.Project, int, error) {
	projectItem := projects.Project{
		Status:            "draft",
		JianyingDraftPath: "",
		Description:       "",
		OriginalTopic:     "",
		EpisodeTitle:      "",
	}

	if value, exists := body["series"]; exists && value != nil {
		seriesID := strings.TrimSpace(fmt.Sprint(value))
		if seriesID != "" && seriesID != "<nil>" {
			normalized := normalizeUUID(seriesID)
			var seriesItem projects.Series
			if err := app.DB.First(&seriesItem, "id = ?", normalized).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return projectItem, http.StatusBadRequest, fmt.Errorf("series not found")
				}
				return projectItem, http.StatusInternalServerError, err
			}
			projectItem.SeriesID = &normalized
			projectItem.UserID = seriesItem.UserID
		}
	}

	if value, exists := body["name"]; exists && value != nil {
		projectItem.Name = strings.TrimSpace(fmt.Sprint(value))
	}
	if value, exists := body["description"]; exists && value != nil {
		projectItem.Description = strings.TrimSpace(fmt.Sprint(value))
	}
	if value, exists := body["original_topic"]; exists && value != nil {
		projectItem.OriginalTopic = strings.TrimSpace(fmt.Sprint(value))
	}
	if value, exists := body["episode_title"]; exists && value != nil {
		projectItem.EpisodeTitle = strings.TrimSpace(fmt.Sprint(value))
	}
	if value, exists := body["status"]; exists && value != nil {
		status := strings.TrimSpace(fmt.Sprint(value))
		if status != "" && status != "<nil>" {
			projectItem.Status = status
		}
	}
	if value, exists := body["prompt_template_set"]; exists && value != nil {
		promptSetID := strings.TrimSpace(fmt.Sprint(value))
		if promptSetID != "" && promptSetID != "<nil>" {
			normalized := normalizeUUID(promptSetID)
			projectItem.PromptTemplateSetID = &normalized
		}
	}
	if value, exists := body["episode_number"]; exists && value != nil {
		parsed, err := coerceInt(value)
		if err != nil {
			return projectItem, http.StatusBadRequest, fmt.Errorf("episode_number must be an integer")
		}
		projectItem.EpisodeNumber = &parsed
	}
	if value, exists := body["sort_order"]; exists && value != nil {
		parsed, err := coerceInt(value)
		if err != nil {
			return projectItem, http.StatusBadRequest, fmt.Errorf("sort_order must be an integer")
		}
		projectItem.SortOrder = parsed
	}
	if value, exists := body["user"]; exists && value != nil {
		parsed, err := coerceInt(value)
		if err != nil || parsed <= 0 {
			return projectItem, http.StatusBadRequest, fmt.Errorf("user must be a positive integer")
		}
		projectItem.UserID = uint(parsed)
	}

	if strings.TrimSpace(projectItem.OriginalTopic) == "" {
		return projectItem, http.StatusBadRequest, fmt.Errorf("original_topic is required")
	}
	if strings.TrimSpace(projectItem.EpisodeTitle) == "" {
		return projectItem, http.StatusBadRequest, fmt.Errorf("episode_title is required")
	}

	if projectItem.SeriesID != nil && projectItem.EpisodeNumber == nil {
		nextNumber, err := nextProjectEpisodeNumber(app.DB, *projectItem.SeriesID)
		if err != nil {
			return projectItem, http.StatusInternalServerError, err
		}
		projectItem.EpisodeNumber = &nextNumber
	}

	if strings.TrimSpace(projectItem.Name) == "" {
		if projectItem.EpisodeNumber != nil {
			projectItem.Name = fmt.Sprintf("镜头 %d", *projectItem.EpisodeNumber)
		} else {
			projectItem.Name = projectItem.EpisodeTitle
		}
	}

	if projectItem.SeriesID != nil && projectItem.SortOrder == 0 && projectItem.EpisodeNumber != nil {
		projectItem.SortOrder = *projectItem.EpisodeNumber
	}

	if projectItem.UserID == 0 {
		projectItem.UserID = 1
	}

	if projectItem.PromptTemplateSetID == nil && projectItem.SeriesID != nil {
		latestPromptSetID, err := latestProjectPromptTemplateSet(app.DB, *projectItem.SeriesID)
		if err != nil {
			return projectItem, http.StatusInternalServerError, err
		}
		projectItem.PromptTemplateSetID = latestPromptSetID
	}

	return projectItem, http.StatusOK, nil
}

func initializeProjectResources(db *gorm.DB, projectItem projects.Project) error {
	stageTypes := []string{
		"rewrite",
		"asset_extraction",
		"storyboard",
		"image_generation",
		"multi_grid_image",
		"camera_movement",
		"video_generation",
		"image_edit",
	}

	for _, stageType := range stageTypes {
		stage := projects.ProjectStage{
			ProjectID:    projectItem.ID,
			StageType:    stageType,
			Status:       "pending",
			ErrorMessage: "",
		}
		if err := db.FirstOrCreate(&stage, projects.ProjectStage{
			ProjectID: projectItem.ID,
			StageType: stageType,
		}).Error; err != nil {
			return err
		}
	}

	modelConfig := projects.ProjectModelConfig{
		ProjectID:           projectItem.ID,
		LoadBalanceStrategy: "weighted",
	}
	if err := db.FirstOrCreate(&modelConfig, projects.ProjectModelConfig{
		ProjectID: projectItem.ID,
	}).Error; err != nil {
		return err
	}

	rewrite := content.ContentRewrite{
		ProjectID:          projectItem.ID,
		OriginalText:       projectItem.OriginalTopic,
		RewrittenText:      "",
		PromptUsed:         "",
		GenerationMetadata: json.RawMessage("{}"),
	}
	if err := db.FirstOrCreate(&rewrite, content.ContentRewrite{
		ProjectID: projectItem.ID,
	}).Error; err != nil {
		return err
	}

	return nil
}

func nextProjectEpisodeNumber(db *gorm.DB, seriesID string) (int, error) {
	var latest projects.Project
	if err := db.Where("series_id = ?", seriesID).
		Order("sort_order desc").
		Order("episode_number desc").
		Order("created_at desc").
		First(&latest).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 1, nil
		}
		return 0, err
	}

	if latest.EpisodeNumber != nil && *latest.EpisodeNumber > 0 {
		return *latest.EpisodeNumber + 1, nil
	}
	if latest.SortOrder > 0 {
		return latest.SortOrder + 1, nil
	}
	return 1, nil
}

func latestProjectPromptTemplateSet(db *gorm.DB, seriesID string) (*string, error) {
	var latest projects.Project
	if err := db.Where("series_id = ? AND prompt_template_set_id IS NOT NULL", seriesID).
		Order("sort_order desc").
		Order("episode_number desc").
		Order("created_at desc").
		First(&latest).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return latest.PromptTemplateSetID, nil
}

func serializeGlobalVariableListItem(app *bootstrap.Application, item prompts.GlobalVariable) gin.H {
	return gin.H{
		"id":                    formatUUID(item.ID),
		"key":                   item.Key,
		"value":                 item.Value,
		"typed_value":           typedVariableValue(app, item),
		"variable_type":         item.VariableType,
		"variable_type_display": displayValue(variableTypeDisplay, item.VariableType),
		"scope":                 item.Scope,
		"scope_display":         displayValue(scopeDisplay, item.Scope),
		"group":                 item.Group,
		"description":           item.Description,
		"is_active":             item.IsActive,
		"created_at":            item.CreatedAt,
		"updated_at":            item.UpdatedAt,
		"image_file":            nullableString(item.ImageFile),
		"image_url":             buildMediaURL(app, item.ImageFile),
	}
}

func typedVariableValue(app *bootstrap.Application, item prompts.GlobalVariable) interface{} {
	switch item.VariableType {
	case "number":
		if strings.Contains(item.Value, ".") {
			var out float64
			if err := json.Unmarshal([]byte(item.Value), &out); err == nil {
				return out
			}
		}
		var out int64
		if err := json.Unmarshal([]byte(item.Value), &out); err == nil {
			return out
		}
		return 0
	case "boolean":
		value := strings.ToLower(strings.TrimSpace(item.Value))
		return value == "true" || value == "1" || value == "yes" || value == "on"
	case "json":
		return parseJSONString(item.Value, map[string]interface{}{})
	case "image":
		if item.ImageFile != nil && strings.TrimSpace(*item.ImageFile) != "" {
			return buildMediaURL(app, item.ImageFile)
		}
		return item.Value
	default:
		return item.Value
	}
}

func serveStorageFile(c *gin.Context, root string, relativePath string) {
	cleanRelative := filepath.Clean(strings.TrimSpace(relativePath))
	cleanRelative = strings.TrimLeft(cleanRelative, `\/`)

	resolvedRoot, err := filepath.Abs(root)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
		return
	}

	target := filepath.Join(resolvedRoot, cleanRelative)
	resolvedTarget, err := filepath.Abs(target)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
		return
	}

	if !strings.HasPrefix(strings.ToLower(resolvedTarget), strings.ToLower(resolvedRoot)) {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
		return
	}

	info, err := os.Stat(resolvedTarget)
	if err != nil || info.IsDir() {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
		return
	}

	if contentType := mime.TypeByExtension(filepath.Ext(resolvedTarget)); contentType != "" {
		c.Header("Content-Type", contentType)
	}
	c.File(resolvedTarget)
}

func countProjects(db *gorm.DB, seriesID string, status string) (int64, error) {
	query := db.Model(&projects.Project{}).Where("series_id = ?", seriesID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var count int64
	return count, query.Count(&count).Error
}

func lookupUsername(db *gorm.DB, userID uint) (string, error) {
	var user users.User
	if err := db.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return user.Username, nil
}

func lookupSeriesName(db *gorm.DB, id string) (string, error) {
	var item projects.Series
	if err := db.First(&item, "id = ?", normalizeUUID(id)).Error; err != nil {
		return "", err
	}
	return item.Name, nil
}

func lookupPromptTemplateSetName(db *gorm.DB, id string) (string, error) {
	var item prompts.PromptTemplateSet
	if err := db.First(&item, "id = ?", normalizeUUID(id)).Error; err != nil {
		return "", err
	}
	return item.Name, nil
}

func lookupQueueInfo(db *gorm.DB, item projects.Project) (interface{}, interface{}, error) {
	var queueTask projects.EpisodeTaskQueue
	if err := db.Where("project_id = ? AND status in ?", item.ID, []string{"waiting", "running"}).
		Order("created_at asc").
		First(&queueTask).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, nil
		}
		return nil, nil, err
	}

	var position int64 = 1
	if item.SeriesID != nil {
		if err := db.Model(&projects.EpisodeTaskQueue{}).
			Where("series_id = ? AND status in ? AND created_at < ?", *item.SeriesID, []string{"waiting", "running"}, queueTask.CreatedAt).
			Count(&position).Error; err != nil {
			return nil, nil, err
		}
		position++
	}

	return queueTask.Status, position, nil
}

func loadConfigProviders(db *gorm.DB, joinTable string, configID string) ([]modeldomain.ModelProvider, error) {
	var providers []modeldomain.ModelProvider
	err := db.Table("model_providers").
		Joins(fmt.Sprintf("join %s on %s.modelprovider_id = model_providers.id", joinTable, joinTable)).
		Where(fmt.Sprintf("%s.projectmodelconfig_id = ?", joinTable), configID).
		Order("model_providers.priority desc").
		Order("model_providers.created_at desc").
		Find(&providers).Error
	return providers, err
}

func providerIDs(items []modeldomain.ModelProvider) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, formatUUID(item.ID))
	}
	return out
}

func providerNames(items []modeldomain.ModelProvider) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Name)
	}
	return out
}

func serializeProviderDetails(items []modeldomain.ModelProvider) []gin.H {
	out := make([]gin.H, 0, len(items))
	for _, item := range items {
		out = append(out, gin.H{
			"id":            formatUUID(item.ID),
			"name":          item.Name,
			"provider_type": item.ProviderType,
			"model_name":    item.ModelName,
			"is_active":     item.IsActive,
			"priority":      item.Priority,
		})
	}
	return out
}

func lookupModelProvider(db *gorm.DB, id *string) (interface{}, error) {
	if id == nil || strings.TrimSpace(*id) == "" {
		return nil, nil
	}

	var provider modeldomain.ModelProvider
	if err := db.First(&provider, "id = ?", normalizeUUID(*id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return gin.H{
		"id":         formatUUID(provider.ID),
		"name":       provider.Name,
		"model_name": provider.ModelName,
	}, nil
}

func parseJSONValue(raw json.RawMessage, fallback interface{}) interface{} {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return fallback
	}
	var value interface{}
	if err := json.Unmarshal(raw, &value); err != nil {
		return fallback
	}
	return value
}

func parseJSONString(raw string, fallback interface{}) interface{} {
	if strings.TrimSpace(raw) == "" {
		return fallback
	}
	var value interface{}
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return fallback
	}
	return value
}

func buildMediaURL(app *bootstrap.Application, rel *string) interface{} {
	if rel == nil || strings.TrimSpace(*rel) == "" {
		return nil
	}

	trimmed := filepath.ToSlash(strings.TrimLeft(strings.TrimSpace(*rel), "/\\"))
	mediaURL := strings.TrimRight(app.Config.Storage.MediaURL, "/")
	return mediaURL + "/" + trimmed
}

func coerceInt(value interface{}) (int, error) {
	switch typed := value.(type) {
	case float64:
		return int(typed), nil
	case float32:
		return int(typed), nil
	case int:
		return typed, nil
	case int8:
		return int(typed), nil
	case int16:
		return int(typed), nil
	case int32:
		return int(typed), nil
	case int64:
		return int(typed), nil
	case uint:
		return int(typed), nil
	case uint8:
		return int(typed), nil
	case uint16:
		return int(typed), nil
	case uint32:
		return int(typed), nil
	case uint64:
		return int(typed), nil
	case json.Number:
		parsed, err := typed.Int64()
		return int(parsed), err
	case string:
		var parsed int
		_, err := fmt.Sscanf(strings.TrimSpace(typed), "%d", &parsed)
		return parsed, err
	default:
		return 0, fmt.Errorf("unsupported int value")
	}
}

func normalizeUUID(raw string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), "-", ""))
}

func isDuplicateConstraintError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "duplicate") ||
		strings.Contains(message, "unique constraint") ||
		strings.Contains(message, "unique failed") ||
		strings.Contains(message, "duplicated key")
}

func formatUUID(raw string) string {
	normalized := normalizeUUID(raw)
	if len(normalized) != 32 {
		return strings.TrimSpace(raw)
	}
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		normalized[0:8],
		normalized[8:12],
		normalized[12:16],
		normalized[16:20],
		normalized[20:32],
	)
}

func formatNullableUUID(raw *string) interface{} {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	return formatUUID(*raw)
}

func nullableString(raw *string) interface{} {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	return *raw
}

func displayValue(values map[string]string, key string) string {
	if value, ok := values[key]; ok {
		return value
	}
	return key
}

func mathRound(value float64, precision int) float64 {
	pow := 1.0
	for i := 0; i < precision; i++ {
		pow *= 10
	}
	if value >= 0 {
		return float64(int(value*pow+0.5)) / pow
	}
	return float64(int(value*pow-0.5)) / pow
}
