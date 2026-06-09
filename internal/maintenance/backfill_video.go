package maintenance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"videoBackend/internal/config"
	"videoBackend/internal/domain/content"
	"videoBackend/internal/domain/projects"
	settingsdomain "videoBackend/internal/domain/settings"
	"videoBackend/internal/domain/shared"
	"videoBackend/internal/storage"

	"gorm.io/gorm"
)

type VideoBackfillReport struct {
	ProjectID        string
	StageID          string
	GeneratedVideoID string
	VideoURL         string
	StoragePath      string
	FileSize         int64
	CreatedVideoRow  bool
}

func BackfillProjectVideo(db *gorm.DB, cfg *config.Config, projectID string, rawVideoPath string) (*VideoBackfillReport, error) {
	if db == nil {
		return nil, errors.New("mysql db is nil")
	}
	if cfg == nil {
		return nil, errors.New("config is nil")
	}

	projectID = normalizeCompactID(projectID)
	if projectID == "" {
		return nil, errors.New("project_id is required")
	}

	relativePath := storage.CleanStorageVideoRelativePath(rawVideoPath)
	if relativePath == "" {
		return nil, errors.New("video path is invalid")
	}

	fullPath := filepath.Join(storage.VideoRoot(cfg), filepath.FromSlash(relativePath))
	info, err := os.Stat(fullPath)
	if err != nil {
		return nil, fmt.Errorf("video file not found: %w", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("video path is a directory: %s", fullPath)
	}

	localURL := storage.StorageVideoURL(relativePath)
	now := time.Now()
	report := &VideoBackfillReport{
		ProjectID:   projectID,
		VideoURL:    localURL,
		StoragePath: relativePath,
		FileSize:    info.Size(),
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		var project projects.Project
		if err := tx.First(&project, "id = ?", projectID).Error; err != nil {
			return err
		}

		stage, err := findOrCreateVideoStage(tx, projectID, now)
		if err != nil {
			return err
		}
		report.StageID = stage.ID

		outputData, err := decodeOutputData(stage.OutputData)
		if err != nil {
			return err
		}

		videoID := "manual-" + shared.NewUUID()
		videoItem := map[string]interface{}{
			"id":                 videoID,
			"generated_id":       videoID,
			"task_id":            videoID,
			"status":             "completed",
			"url":                localURL,
			"video_url":          localURL,
			"output_url":         localURL,
			"storage_path":       relativePath,
			"file_size":          info.Size(),
			"duration":           0,
			"width":              0,
			"height":             0,
			"fps":                24,
			"created_at":         now.Format(time.RFC3339),
			"generated_at":       now.Format(time.RFC3339),
			"status_update_time": now.UnixMilli(),
			"source":             "manual_backfill",
		}

		videos := prependUniqueVideo(outputData, videoItem)
		outputData["id"] = "manual-backfill-" + now.Format("20060102150405")
		outputData["object"] = "list"
		outputData["created"] = now.Unix()
		outputData["status"] = "completed"
		outputData["model"] = "manual-backfill"
		outputData["provider"] = map[string]interface{}{
			"id":                    settingsdomain.DefaultVideoProviderSettingKey,
			"name":                  "Manual Backfill",
			"provider_type":         "image2video",
			"provider_type_display": "Video",
			"model_name":            "manual-backfill",
		}
		outputData["videos"] = videos
		outputData["data"] = videos
		outputData["content"] = map[string]interface{}{"video_url": localURL}
		outputData["localized"] = true
		outputData["metadata"] = map[string]interface{}{
			"source":        "manual_backfill",
			"storage_path":  relativePath,
			"file_size":     info.Size(),
			"backfilled_at": now.Format(time.RFC3339),
		}
		outputData["updated_at"] = now.Format(time.RFC3339)
		delete(outputData, "video_url")

		encodedOutput, err := json.Marshal(outputData)
		if err != nil {
			return err
		}

		updates := map[string]interface{}{
			"status":        "completed",
			"output_data":   encodedOutput,
			"error_message": "",
			"completed_at":  now,
		}
		if stage.StartedAt == nil {
			updates["started_at"] = now
		}

		if err := tx.Model(&projects.ProjectStage{}).
			Where("id = ?", stage.ID).
			Updates(updates).Error; err != nil {
			return err
		}

		videoRow, created, err := upsertGeneratedVideo(tx, projectID, localURL, relativePath, info.Size(), now)
		if err != nil {
			return err
		}
		report.GeneratedVideoID = videoRow.ID
		report.CreatedVideoRow = created
		return nil
	})
	if err != nil {
		return nil, err
	}

	return report, nil
}

func findOrCreateVideoStage(tx *gorm.DB, projectID string, now time.Time) (*projects.ProjectStage, error) {
	var stage projects.ProjectStage
	err := tx.First(&stage, "project_id = ? AND stage_type = ?", projectID, "video_generation").Error
	if err == nil {
		return &stage, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	stage = projects.ProjectStage{
		ProjectID:    projectID,
		StageType:    "video_generation",
		Status:       "completed",
		ErrorMessage: "",
		MaxRetries:   3,
		StartedAt:    &now,
		CompletedAt:  &now,
	}
	if err := tx.Create(&stage).Error; err != nil {
		return nil, err
	}
	return &stage, nil
}

func decodeOutputData(raw json.RawMessage) (map[string]interface{}, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]interface{}{}, nil
	}

	var outputData map[string]interface{}
	if err := json.Unmarshal(raw, &outputData); err != nil {
		return nil, err
	}
	if outputData == nil {
		outputData = map[string]interface{}{}
	}
	return outputData, nil
}

func prependUniqueVideo(outputData map[string]interface{}, videoItem map[string]interface{}) []map[string]interface{} {
	videos := []map[string]interface{}{videoItem}
	seen := map[string]struct{}{
		videoIdentity(videoItem): {},
	}

	for _, item := range extractVideoItems(outputData["videos"]) {
		key := videoIdentity(item)
		if key == "" {
			key = fmt.Sprintf("idx:%d", len(videos))
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		videos = append(videos, item)
	}
	for _, item := range extractVideoItems(outputData["data"]) {
		key := videoIdentity(item)
		if key == "" {
			key = fmt.Sprintf("idx:%d", len(videos))
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		videos = append(videos, item)
	}
	return videos
}

func extractVideoItems(value interface{}) []map[string]interface{} {
	switch typed := value.(type) {
	case nil:
		return nil
	case []map[string]interface{}:
		return typed
	case []interface{}:
		items := make([]map[string]interface{}, 0, len(typed))
		for _, item := range typed {
			if mapped, ok := item.(map[string]interface{}); ok {
				items = append(items, mapped)
			}
		}
		return items
	case map[string]interface{}:
		if _, ok := typed["url"]; ok {
			return []map[string]interface{}{typed}
		}
		if _, ok := typed["video_url"]; ok {
			return []map[string]interface{}{typed}
		}
		return append(extractVideoItems(typed["videos"]), extractVideoItems(typed["data"])...)
	default:
		return nil
	}
}

func videoIdentity(item map[string]interface{}) string {
	if item == nil {
		return ""
	}
	for _, key := range []string{"storage_path", "url", "video_url", "output_url"} {
		value := strings.TrimSpace(fmt.Sprint(item[key]))
		if value != "" && value != "<nil>" {
			return key + ":" + value
		}
	}
	return ""
}

func upsertGeneratedVideo(
	tx *gorm.DB,
	projectID string,
	localURL string,
	relativePath string,
	fileSize int64,
	now time.Time,
) (*content.GeneratedVideo, bool, error) {
	storyboardID, err := firstStoryboardID(tx, projectID)
	if err != nil {
		return nil, false, err
	}
	imageID, err := firstGeneratedImageID(tx, storyboardID)
	if err != nil {
		return nil, false, err
	}
	cameraID, err := firstCameraMovementID(tx, storyboardID)
	if err != nil {
		return nil, false, err
	}

	params, err := json.Marshal(map[string]interface{}{
		"source":        "manual_backfill",
		"storage_path":  relativePath,
		"backfilled_at": now.Format(time.RFC3339),
	})
	if err != nil {
		return nil, false, err
	}

	var existing content.GeneratedVideo
	err = tx.First(&existing, "video_url = ?", localURL).Error
	if err == nil {
		updates := map[string]interface{}{
			"status":            "completed",
			"file_size":         fileSize,
			"generation_params": json.RawMessage(params),
			"updated_at":        now,
		}
		if err := tx.Model(&existing).Updates(updates).Error; err != nil {
			return nil, false, err
		}
		if err := tx.First(&existing, "id = ?", existing.ID).Error; err != nil {
			return nil, false, err
		}
		return &existing, false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, err
	}

	video := content.GeneratedVideo{
		StoryboardID:     storyboardID,
		ImageID:          imageID,
		CameraMovementID: cameraID,
		VideoURL:         localURL,
		ThumbnailURL:     "",
		Duration:         0,
		Width:            0,
		Height:           0,
		FPS:              24,
		FileSize:         fileSize,
		GenerationParams: json.RawMessage(params),
		Status:           "completed",
		RetryCount:       0,
	}
	if err := tx.Create(&video).Error; err != nil {
		return nil, false, err
	}
	return &video, true, nil
}

func firstStoryboardID(tx *gorm.DB, projectID string) (string, error) {
	var storyboard content.Storyboard
	err := tx.Where("project_id = ?", projectID).Order("sequence_number asc").First(&storyboard).Error
	if err == nil {
		return storyboard.ID, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return shared.NewUUID(), nil
	}
	return "", err
}

func firstGeneratedImageID(tx *gorm.DB, storyboardID string) (string, error) {
	var image content.GeneratedImage
	err := tx.Where("storyboard_id = ?", storyboardID).Order("created_at desc").First(&image).Error
	if err == nil {
		return image.ID, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return shared.NewUUID(), nil
	}
	return "", err
}

func firstCameraMovementID(tx *gorm.DB, storyboardID string) (string, error) {
	var camera content.CameraMovement
	err := tx.Where("storyboard_id = ?", storyboardID).Order("created_at desc").First(&camera).Error
	if err == nil {
		return camera.ID, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return shared.NewUUID(), nil
	}
	return "", err
}

func normalizeCompactID(raw string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), "-", ""))
}
