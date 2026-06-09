package handler

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"videoBackend/internal/aiprofiles"
	"videoBackend/internal/bootstrap"
	projectdomain "videoBackend/internal/domain/projects"
	settingsdomain "videoBackend/internal/domain/settings"
	"videoBackend/internal/storage"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

type aiVideoProfile struct {
	Name            string         `yaml:"name"`
	ProviderType    string         `yaml:"provider_type"`
	APIURL          string         `yaml:"api_url"`
	APIKey          string         `yaml:"api_key"`
	AccessKey       string         `yaml:"access_key"`
	SecretKey       string         `yaml:"secret_key"`
	Model           string         `yaml:"model"`
	ExecutorClass   string         `yaml:"executor_class"`
	Timeout         int            `yaml:"timeout"`
	Duration        int            `yaml:"duration"`
	PublicBaseURL   string         `yaml:"public_base_url"`
	Region          string         `yaml:"region"`
	Service         string         `yaml:"service"`
	RequestKey      string         `yaml:"request_key"`
	APIVersion      string         `yaml:"api_version"`
	SubmitAction    string         `yaml:"submit_action"`
	QueryAction     string         `yaml:"query_action"`
	Ratio           string         `yaml:"ratio"`
	DurationMode    string         `yaml:"duration_mode"`
	Language        string         `yaml:"language"`
	EnableWatermark bool           `yaml:"enable_watermark"`
	Extra           map[string]any `yaml:",inline"`
}

type aiProfilesFile struct {
	Video aiVideoProfile `yaml:"video"`
}

const (
	videoTaskWatcherScanInterval = 2 * time.Minute
	videoTaskWatcherPollInterval = 2 * time.Minute
	videoTaskWatcherInitialDelay = 30 * time.Second
	videoGenerationStageType     = "video_generation"
)

var (
	videoTaskWatcherApps sync.Map
	activeVideoWatchers  sync.Map
)

func StartVideoTaskWatcher(app *bootstrap.Application) {
	if app == nil || app.DB == nil {
		return
	}
	appKey := fmt.Sprintf("%p", app)
	if _, loaded := videoTaskWatcherApps.LoadOrStore(appKey, struct{}{}); loaded {
		return
	}

	go func() {
		scanAndStartVideoTaskWatchers(app)
		ticker := time.NewTicker(videoTaskWatcherScanInterval)
		defer ticker.Stop()

		for range ticker.C {
			scanAndStartVideoTaskWatchers(app)
		}
	}()
}

func GenerateVideoProxy(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := requestJSONBody(c)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
			return
		}

		prompt := strings.TrimSpace(stringValueFromAny(body["prompt"]))
		if prompt == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "prompt is required."})
			return
		}

		profile, err := loadAIVideoProfile(app)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		projectID := normalizeUUID(stringValueFromAny(body["project_id"]))

		imageInputs := extractReferenceImages(body)
		if isVolcengineVideoProfile(profile) {
			response, statusCode, err := submitVolcengineVideoTask(app, profile, prompt, body, imageInputs)
			if err != nil {
				c.JSON(statusCode, gin.H{"error": err.Error()})
				return
			}
			_, _ = persistVideoStageResponse(app, projectID, response)
			startVideoTaskWatcher(app, projectID, stringValueFromAny(response["task_id"]), videoTaskWatcherInitialDelay)
			c.JSON(statusCode, response)
			return
		}

		payload, err := buildVideoGenerationPayload(app, profile, prompt, body, imageInputs)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, statusCode, err := doJSONRequest(profile.APIURL, profile.APIKey, payload, profileTimeout(profile))
		if err != nil {
			c.JSON(statusCode, gin.H{"error": err.Error()})
			return
		}

		if taskID := normalizeTaskID(result); taskID != "" && !responseContainsVideoData(result) {
			response := gin.H{
				"id":       fmt.Sprintf("vidtask-%d", time.Now().UnixNano()),
				"object":   "video.task",
				"created":  time.Now().Unix(),
				"model":    profile.Model,
				"provider": buildVideoProviderPayload(profile),
				"task_id":  taskID,
				"status":   "queued",
				"metadata": gin.H{
					"mode":        "async",
					"request_url": profile.APIURL,
				},
			}
			_, _ = persistVideoStageResponse(app, projectID, response)
			c.JSON(http.StatusAccepted, response)
			return
		}

		videoItems := normalizeVideoItems(result)
		localizedItems, localized, localizationErr := localizeVideoItems(app, videoItems, profileTimeout(profile))
		if len(localizedItems) > 0 {
			videoItems = localizedItems
		}
		metadata := mapValue(result["metadata"])
		if localizationErr != nil {
			metadata["localization_error"] = localizationErr.Error()
		}
		response := gin.H{
			"id":       fmt.Sprintf("vidgen-%d", time.Now().UnixNano()),
			"object":   "list",
			"created":  time.Now().Unix(),
			"model":    profile.Model,
			"provider": buildVideoProviderPayload(profile),
			"data":     videoItems,
			"videos":   videoItems,
			"status":   "completed",
			"metadata": metadata,
		}
		if localized {
			response["localized"] = true
		}
		if len(videoItems) > 0 {
			response["content"] = gin.H{"video_url": stringValueFromAny(videoItems[0]["url"])}
		}
		_, _ = persistVideoStageResponse(app, projectID, response)
		c.JSON(http.StatusOK, response)
	}
}

func GetVideoTaskStatusProxy(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		profile, err := loadAIVideoProfile(app)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}

		taskID := strings.TrimSpace(c.Param("task_id"))
		if taskID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "task_id is required"})
			return
		}
		projectID := normalizeUUID(strings.TrimSpace(c.Query("project_id")))
		if cachedResponse := cachedCompletedVideoTaskResponse(app, projectID, taskID, profile); cachedResponse != nil {
			c.JSON(http.StatusOK, cachedResponse)
			return
		}

		if isVolcengineVideoProfile(profile) {
			response, statusCode, err := queryVolcengineVideoTask(app, profile, taskID)
			if err != nil {
				c.JSON(statusCode, gin.H{"error": err.Error()})
				return
			}
			_, _ = persistVideoStageResponse(app, projectID, response)
			if !isVideoTaskTerminalStatus(stringValueFromAny(response["status"])) {
				startVideoTaskWatcher(app, projectID, taskID, videoTaskWatcherInitialDelay)
			}
			c.JSON(statusCode, response)
			return
		}

		taskURLCandidates := buildVideoTaskStatusURLs(profile, taskID)
		var lastErr error
		var bestResponse gin.H
		for _, taskURL := range taskURLCandidates {
			result, statusCode, err := doGETJSONRequest(taskURL, profile.APIKey, profileTimeout(profile))
			if err != nil {
				lastErr = fmt.Errorf("%s: %w", taskURL, err)
				if statusCode >= 400 && statusCode < 500 {
					continue
				}
				continue
			}

			videoItems := normalizeVideoItems(result)
			if len(videoItems) == 0 {
				if videoURL := extractVideoURL(result); videoURL != "" {
					videoItems = []map[string]interface{}{{"url": videoURL, "video_url": videoURL}}
				}
			}
			localizedItems, localized, localizationErr := localizeVideoItems(app, videoItems, profileTimeout(profile))
			if len(localizedItems) > 0 {
				videoItems = localizedItems
			}
			statusValue := extractVideoTaskStatus(result)
			metadata := mapValue(result["metadata"])
			if localizationErr != nil {
				metadata["localization_error"] = localizationErr.Error()
			}
			response := gin.H{
				"task_id":  taskID,
				"status":   firstNonEmpty(stringValueFromAny(result["status"]), statusValue),
				"model":    profile.Model,
				"provider": buildVideoProviderPayload(profile),
				"metadata": metadata,
			}
			if len(videoItems) > 0 {
				response["data"] = videoItems
				response["videos"] = videoItems
				response["content"] = gin.H{"video_url": stringValueFromAny(videoItems[0]["url"])}
				if localized {
					response["localized"] = true
				}
				if statusValue == "" || !isVideoTaskTerminalStatus(statusValue) {
					response["status"] = "completed"
					statusValue = "completed"
				}
				response["video_url"] = stringValueFromAny(videoItems[0]["url"])
			} else if data, ok := result["data"]; ok {
				response["data"] = data
			}
			if content, ok := result["content"]; ok {
				response["content"] = content
				if contentMap, ok := content.(map[string]interface{}); ok {
					if videoURL := firstNonEmpty(
						stringValueFromAny(contentMap["video_url"]),
						stringValueFromAny(contentMap["url"]),
					); videoURL != "" {
						response["video_url"] = videoURL
					}
				}
			}
			if errValue := stringValueFromAny(result["error"]); errValue != "" {
				response["error"] = errValue
			}

			if statusValue == "" {
				response["status"] = "queued"
			} else if isVideoTaskSuccessStatus(statusValue) {
				response["status"] = "completed"
			}

			if responseHasVideoURL(response) {
				_, _ = persistVideoStageResponse(app, projectID, response)
				c.JSON(http.StatusOK, response)
				return
			}
			if bestResponse == nil || responseRank(response) > responseRank(bestResponse) {
				bestResponse = response
			}
			if !isVideoTaskSuccessStatus(statusValue) {
				_, _ = persistVideoStageResponse(app, projectID, response)
				c.JSON(http.StatusOK, response)
				return
			}
		}

		if bestResponse != nil {
			_, _ = persistVideoStageResponse(app, projectID, bestResponse)
			c.JSON(http.StatusOK, bestResponse)
			return
		}

		if lastErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Video task status query failed: %v", lastErr)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Video task status query failed"})
	}
}

func loadAIVideoProfile(app *bootstrap.Application) (*aiVideoProfile, error) {
	setting, err := ensureVideoProviderSetting(app)
	if err != nil {
		return nil, err
	}

	profile := &aiVideoProfile{
		Name:            "Database Video Profile",
		ProviderType:    normalizeVideoProviderType(setting.ProviderType),
		APIURL:          strings.TrimSpace(setting.APIURL),
		APIKey:          strings.TrimSpace(setting.APIKey),
		AccessKey:       strings.TrimSpace(setting.AccessKey),
		SecretKey:       strings.TrimSpace(setting.SecretKey),
		Model:           strings.TrimSpace(setting.ModelName),
		Timeout:         setting.RequestTimeoutSeconds,
		Duration:        setting.DurationSeconds,
		PublicBaseURL:   strings.TrimSpace(setting.PublicBaseURL),
		Region:          strings.TrimSpace(setting.Region),
		Service:         strings.TrimSpace(setting.Service),
		RequestKey:      strings.TrimSpace(setting.RequestKey),
		APIVersion:      strings.TrimSpace(setting.APIVersion),
		SubmitAction:    strings.TrimSpace(setting.SubmitAction),
		QueryAction:     strings.TrimSpace(setting.QueryAction),
		Ratio:           strings.TrimSpace(setting.Ratio),
		DurationMode:    strings.TrimSpace(setting.DurationMode),
		Language:        strings.TrimSpace(setting.Language),
		EnableWatermark: setting.EnableWatermark,
		Extra:           map[string]any{},
	}
	if strings.TrimSpace(setting.TaskStatusURL) != "" {
		profile.Extra["task_status_url"] = strings.TrimSpace(setting.TaskStatusURL)
	}

	if isVolcengineVideoProfile(profile) {
		if strings.TrimSpace(profile.APIURL) == "" ||
			strings.TrimSpace(resolveVolcengineAccessKey(profile)) == "" ||
			strings.TrimSpace(profile.SecretKey) == "" ||
			strings.TrimSpace(profile.RequestKey) == "" {
			return nil, fmt.Errorf("volcengine video provider setting is incomplete")
		}
		if strings.TrimSpace(profile.Model) == "" {
			profile.Model = strings.TrimSpace(profile.RequestKey)
		}
		return profile, nil
	}

	if strings.TrimSpace(profile.APIURL) == "" || strings.TrimSpace(profile.APIKey) == "" || strings.TrimSpace(profile.Model) == "" {
		return nil, fmt.Errorf("video provider setting is incomplete")
	}
	return profile, nil
}

func loadLegacyAIVideoProfile(app *bootstrap.Application) (*aiVideoProfile, error) {
	profilePath := aiprofiles.FilePath(app.Config)
	data, err := os.ReadFile(profilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load ai_model_profiles.yaml")
	}

	var profiles aiProfilesFile
	if err := yaml.Unmarshal(data, &profiles); err != nil {
		return nil, fmt.Errorf("failed to parse ai_model_profiles.yaml")
	}

	profile := profiles.Video
	if strings.TrimSpace(profile.APIURL) == "" || strings.TrimSpace(profile.APIKey) == "" || strings.TrimSpace(profile.Model) == "" {
		return nil, fmt.Errorf("No available video profile in ai_model_profiles.yaml.")
	}
	return &profile, nil
}

func profileTimeout(profile *aiVideoProfile) time.Duration {
	timeout := profile.Timeout
	if timeout <= 0 {
		timeout = 60
	}
	return time.Duration(timeout) * time.Second
}

func extractReferenceImages(body map[string]interface{}) []string {
	candidates := []string{"images", "source_images", "image"}
	results := make([]string, 0)
	seen := make(map[string]struct{})

	for _, key := range candidates {
		values := ensureStringList(body[key])
		for _, value := range values {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			if _, ok := seen[value]; ok {
				continue
			}
			seen[value] = struct{}{}
			results = append(results, value)
		}
	}

	return results
}

func ensureStringList(value interface{}) []string {
	switch typed := value.(type) {
	case nil:
		return nil
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil
		}
		return []string{typed}
	case []string:
		return typed
	case []interface{}:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			text := strings.TrimSpace(stringValueFromAny(item))
			if text != "" {
				out = append(out, text)
			}
		}
		return out
	default:
		text := strings.TrimSpace(stringValueFromAny(typed))
		if text == "" {
			return nil
		}
		return []string{text}
	}
}

func stringValueFromAny(value interface{}) string {
	if value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	default:
		return fmt.Sprint(typed)
	}
}

func isVolcengineVideoProfile(profile *aiVideoProfile) bool {
	if profile == nil {
		return false
	}
	providerType := normalizeVideoProviderType(profile.ProviderType)
	return providerType == videoProviderTypeVolcengine ||
		strings.Contains(strings.ToLower(strings.TrimSpace(profile.APIURL)), "visual.volcengineapi.com")
}

func submitVolcengineVideoTask(
	app *bootstrap.Application,
	profile *aiVideoProfile,
	prompt string,
	body map[string]interface{},
	imageInputs []string,
) (gin.H, int, error) {
	payload, err := buildVolcengineSubmitPayload(app, profile, prompt, body, imageInputs)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}

	result, statusCode, err := doVolcengineJSONRequest(profile, profile.SubmitAction, payload, profileTimeout(profile))
	if err != nil {
		return nil, statusCode, err
	}
	if code := parseIntWithDefault(result["code"], 0); code != 10000 {
		return nil, http.StatusBadGateway, fmt.Errorf("volcengine submit failed: %s", volcengineMessage(result))
	}

	taskID := normalizeTaskID(result)
	if taskID == "" {
		return nil, http.StatusBadGateway, fmt.Errorf("volcengine submit did not return task_id")
	}

	response := gin.H{
		"id":       fmt.Sprintf("vidtask-%d", time.Now().UnixNano()),
		"object":   "video.task",
		"created":  time.Now().Unix(),
		"model":    firstNonEmpty(profile.Model, profile.RequestKey),
		"provider": buildVideoProviderPayload(profile),
		"task_id":  taskID,
		"status":   "queued",
		"metadata": gin.H{
			"mode":          "async",
			"provider_type": videoProviderTypeVolcengine,
			"request_id":    stringValueFromAny(result["request_id"]),
			"upstream_code": parseIntWithDefault(result["code"], 0),
			"request_url":   buildVolcengineActionURL(profile.APIURL, profile.SubmitAction, profile.APIVersion),
		},
	}
	return response, http.StatusAccepted, nil
}

func queryVolcengineVideoTask(app *bootstrap.Application, profile *aiVideoProfile, taskID string) (gin.H, int, error) {
	payload := map[string]interface{}{
		"req_key": strings.TrimSpace(profile.RequestKey),
		"task_id": strings.TrimSpace(taskID),
	}
	result, statusCode, err := doVolcengineJSONRequest(profile, profile.QueryAction, payload, profileTimeout(profile))
	if err != nil {
		return nil, statusCode, err
	}

	metadata := gin.H{
		"provider_type": videoProviderTypeVolcengine,
		"request_id":    stringValueFromAny(result["request_id"]),
		"upstream_code": parseIntWithDefault(result["code"], 0),
	}
	if elapsed := strings.TrimSpace(stringValueFromAny(result["time_elapsed"])); elapsed != "" {
		metadata["time_elapsed"] = elapsed
	}

	if code := parseIntWithDefault(result["code"], 0); code != 10000 {
		response := gin.H{
			"task_id":  taskID,
			"status":   "failed",
			"model":    firstNonEmpty(profile.Model, profile.RequestKey),
			"provider": buildVideoProviderPayload(profile),
			"error":    volcengineMessage(result),
			"message":  volcengineMessage(result),
			"metadata": metadata,
		}
		return response, http.StatusOK, nil
	}

	data := mapValue(result["data"])
	statusValue := strings.ToLower(strings.TrimSpace(stringValueFromAny(data["status"])))
	videoURL := strings.TrimSpace(stringValueFromAny(data["video_url"]))
	if respData := strings.TrimSpace(stringValueFromAny(data["resp_data"])); respData != "" {
		metadata["resp_data"] = respData
		if parsedRespData := parseJSONStringObject(respData); parsedRespData != nil {
			metadata["resp_data_parsed"] = parsedRespData
		}
	}
	if tagged, ok := data["aigc_meta_tagged"]; ok {
		metadata["aigc_meta_tagged"] = tagged
	}

	responseStatus := mapVolcengineTaskStatus(statusValue, videoURL)
	response := gin.H{
		"task_id":  taskID,
		"status":   responseStatus,
		"model":    firstNonEmpty(profile.Model, profile.RequestKey),
		"provider": buildVideoProviderPayload(profile),
		"metadata": metadata,
	}

	if len(data) > 0 {
		response["upstream_data"] = data
	}
	if videoURL != "" {
		videoItems := []map[string]interface{}{{
			"id":         taskID,
			"task_id":    taskID,
			"url":        videoURL,
			"video_url":  videoURL,
			"status":     "completed",
			"created_at": time.Now().UTC().Format(time.RFC3339),
		}}
		localizedItems, localized, localizationErr := localizeVideoItems(app, videoItems, profileTimeout(profile))
		if len(localizedItems) > 0 {
			videoItems = localizedItems
		}
		if localizationErr != nil {
			metadata["localization_error"] = localizationErr.Error()
		}
		response["data"] = videoItems
		response["videos"] = videoItems
		response["content"] = gin.H{"video_url": stringValueFromAny(videoItems[0]["url"])}
		response["video_url"] = stringValueFromAny(videoItems[0]["url"])
		if localized {
			response["localized"] = true
		}
	}

	if responseStatus == "failed" && strings.TrimSpace(stringValueFromAny(response["error"])) == "" {
		response["error"] = firstNonEmpty(volcengineMessage(result), statusValue)
	}
	return response, http.StatusOK, nil
}

func scanAndStartVideoTaskWatchers(app *bootstrap.Application) {
	if app == nil || app.DB == nil {
		return
	}

	var stages []projectdomain.ProjectStage
	if err := app.DB.
		Where("stage_type = ? AND status in ?", videoGenerationStageType, []string{"pending", "queued", "processing", "running"}).
		Find(&stages).Error; err != nil {
		return
	}

	for i := range stages {
		stage := stages[i]
		outputData, err := decodeStageOutputData(&stage)
		if err != nil {
			continue
		}
		taskID := videoStageTaskID(outputData)
		if taskID == "" || videoStageHasVideoForTask(outputData, taskID) || isVideoTaskTerminalStatus(stringValueFromAny(outputData["status"])) {
			continue
		}
		startVideoTaskWatcher(app, stage.ProjectID, taskID, 0)
	}
}

func startVideoTaskWatcher(app *bootstrap.Application, projectID, taskID string, initialDelay time.Duration) {
	if app == nil || app.DB == nil {
		return
	}
	projectID = normalizeUUID(projectID)
	taskID = strings.TrimSpace(taskID)
	if projectID == "" || taskID == "" {
		return
	}

	watcherKey := projectID + ":" + taskID
	if _, loaded := activeVideoWatchers.LoadOrStore(watcherKey, struct{}{}); loaded {
		return
	}

	go runVideoTaskWatcher(app, projectID, taskID, watcherKey, initialDelay)
}

func runVideoTaskWatcher(app *bootstrap.Application, projectID, taskID, watcherKey string, initialDelay time.Duration) {
	defer activeVideoWatchers.Delete(watcherKey)

	if initialDelay > 0 {
		time.Sleep(initialDelay)
	}

	for {
		shouldStop, err := videoTaskWatcherShouldStop(app, projectID, taskID)
		if err != nil {
			recordVideoTaskWatcherError(app, projectID, taskID, err)
			time.Sleep(videoTaskWatcherPollInterval)
			continue
		}
		if shouldStop {
			return
		}

		profile, err := loadAIVideoProfile(app)
		if err != nil {
			recordVideoTaskWatcherError(app, projectID, taskID, err)
			time.Sleep(videoTaskWatcherPollInterval)
			continue
		}
		if !isVolcengineVideoProfile(profile) {
			return
		}

		response, _, err := queryVolcengineVideoTask(app, profile, taskID)
		if err != nil {
			recordVideoTaskWatcherError(app, projectID, taskID, err)
			time.Sleep(videoTaskWatcherPollInterval)
			continue
		}

		persistedResponse := response
		if mergedResponse, err := persistVideoStageResponse(app, projectID, response); err == nil && mergedResponse != nil {
			persistedResponse = mergedResponse
		} else if err != nil {
			recordVideoTaskWatcherError(app, projectID, taskID, err)
			time.Sleep(videoTaskWatcherPollInterval)
			continue
		}

		if videoStageHasVideoForTask(persistedResponse, taskID) || isVideoTaskTerminalStatus(stringValueFromAny(persistedResponse["status"])) {
			return
		}
		time.Sleep(videoTaskWatcherPollInterval)
	}
}

func videoTaskWatcherShouldStop(app *bootstrap.Application, projectID, taskID string) (bool, error) {
	stage := &projectdomain.ProjectStage{}
	if err := app.DB.
		Where("project_id = ? AND stage_type = ?", projectID, videoGenerationStageType).
		First(stage).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "record not found") {
			return true, nil
		}
		return false, err
	}

	outputData, err := decodeStageOutputData(stage)
	if err != nil {
		return false, err
	}
	currentTaskID := videoStageTaskID(outputData)
	if currentTaskID != "" && currentTaskID != strings.TrimSpace(taskID) {
		return true, nil
	}
	if videoStageHasVideoForTask(outputData, taskID) {
		return true, nil
	}
	if isVideoTaskTerminalStatus(stage.Status) || isVideoTaskTerminalStatus(stringValueFromAny(outputData["status"])) {
		return true, nil
	}
	return false, nil
}

func recordVideoTaskWatcherError(app *bootstrap.Application, projectID, taskID string, err error) {
	if app == nil || app.DB == nil || err == nil || strings.TrimSpace(projectID) == "" {
		return
	}

	stage := &projectdomain.ProjectStage{}
	if dbErr := app.DB.
		Where("project_id = ? AND stage_type = ?", projectID, videoGenerationStageType).
		First(stage).Error; dbErr != nil {
		return
	}

	outputData, decodeErr := decodeStageOutputData(stage)
	if decodeErr != nil {
		return
	}
	if outputData == nil {
		outputData = map[string]interface{}{}
	}
	if strings.TrimSpace(stringValueFromAny(outputData["task_id"])) == "" {
		outputData["task_id"] = strings.TrimSpace(taskID)
	}
	metadata := mapValue(outputData["metadata"])
	metadata["last_watcher_error"] = err.Error()
	metadata["last_watcher_error_at"] = time.Now().Format(time.RFC3339)
	outputData["metadata"] = metadata
	outputData["status"] = firstNonEmpty(stringValueFromAny(outputData["status"]), "processing")
	outputData["updated_at"] = time.Now().Format(time.RFC3339)

	encodedOutput, marshalErr := json.Marshal(outputData)
	if marshalErr != nil {
		return
	}
	_ = app.DB.Model(&projectdomain.ProjectStage{}).
		Where("project_id = ? AND stage_type = ?", projectID, videoGenerationStageType).
		Updates(map[string]interface{}{
			"status":      "processing",
			"output_data": encodedOutput,
		}).Error
}

func videoStageTaskID(outputData map[string]interface{}) string {
	if outputData == nil {
		return ""
	}
	metadata := mapValue(outputData["metadata"])
	upstreamData := mapValue(outputData["upstream_data"])
	response := mapValue(outputData["response"])
	return firstNonEmpty(
		stringValueFromAny(outputData["task_id"]),
		stringValueFromAny(outputData["submitted_task_id"]),
		stringValueFromAny(outputData["id"]),
		stringValueFromAny(metadata["task_id"]),
		stringValueFromAny(upstreamData["task_id"]),
		stringValueFromAny(response["task_id"]),
		stringValueFromAny(response["id"]),
	)
}

func videoStageHasVideoForTask(outputData map[string]interface{}, taskID string) bool {
	taskID = strings.TrimSpace(taskID)
	if outputData == nil || taskID == "" {
		return false
	}

	for _, video := range normalizeVideoCollection(outputData) {
		if videoMatchesTask(video, taskID) && cachedVideoIsReusable(video) {
			return true
		}
	}
	return false
}

func buildVolcengineSubmitPayload(
	app *bootstrap.Application,
	profile *aiVideoProfile,
	prompt string,
	body map[string]interface{},
	imageInputs []string,
) (map[string]interface{}, error) {
	imgURLs, err := normalizeVolcengineReferenceURLs(app, profile, imageInputs)
	if err != nil {
		return nil, err
	}
	videoInputs := append([]string{}, ensureStringList(body["video_url_list"])...)
	videoInputs = append(videoInputs, ensureStringList(body["reference_videos"])...)
	videoURLs, err := normalizeVolcengineReferenceURLs(app, profile, videoInputs)
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"req_key":          strings.TrimSpace(profile.RequestKey),
		"prompt":           prompt,
		"ratio":            resolveVolcengineRatio(profile, body),
		"duration":         resolveVolcengineDurationMode(profile, body),
		"language":         resolveVolcengineLanguage(profile, body),
		"enable_watermark": resolveVolcengineWatermark(profile, body),
	}
	if len(imgURLs) > 0 {
		payload["img_url_list"] = imgURLs
	}
	if len(videoURLs) > 0 {
		payload["video_url_list"] = videoURLs
	}
	return payload, nil
}

func normalizeVolcengineReferenceURLs(app *bootstrap.Application, profile *aiVideoProfile, refs []string) ([]string, error) {
	out := make([]string, 0, len(refs))
	seen := make(map[string]struct{})
	for _, ref := range refs {
		normalized, err := normalizeVolcengineReferenceURL(app, profile, ref)
		if err != nil {
			return nil, err
		}
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	return out, nil
}

func normalizeVolcengineReferenceURL(app *bootstrap.Application, profile *aiVideoProfile, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", nil
	}
	if strings.HasPrefix(ref, "data:") {
		return "", fmt.Errorf("volcengine image/video input must be a public URL, data URLs are not supported")
	}

	publicBaseURL := strings.TrimRight(strings.TrimSpace(profile.PublicBaseURL), "/")
	parsed, err := url.Parse(ref)
	if err == nil && parsed.IsAbs() {
		if publicBaseURL != "" && isLocalReferenceHost(parsed.Hostname()) {
			return joinPublicBaseURL(publicBaseURL, parsed.RequestURI()), nil
		}
		return ref, nil
	}

	if strings.HasPrefix(ref, "/") && publicBaseURL != "" {
		return joinPublicBaseURL(publicBaseURL, ref), nil
	}
	if app != nil && app.Config != nil && publicBaseURL != "" {
		mediaURL := strings.TrimRight(app.Config.Storage.MediaURL, "/")
		storageURL := strings.TrimRight(app.Config.Storage.StorageURL, "/")
		if mediaURL != "" && strings.HasPrefix(ref, strings.TrimLeft(mediaURL, "/")+"/") {
			return joinPublicBaseURL(publicBaseURL, "/"+ref), nil
		}
		if storageURL != "" && strings.HasPrefix(ref, strings.TrimLeft(storageURL, "/")+"/") {
			return joinPublicBaseURL(publicBaseURL, "/"+ref), nil
		}
	}
	return ref, nil
}

func isLocalReferenceHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	return host == "localhost" || host == "::1" || strings.HasPrefix(host, "127.")
}

func joinPublicBaseURL(baseURL, pathValue string) string {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	pathValue = "/" + strings.TrimLeft(strings.TrimSpace(pathValue), "/")
	if baseURL == "" {
		return strings.TrimLeft(pathValue, "/")
	}
	return baseURL + pathValue
}

func resolveVolcengineRatio(profile *aiVideoProfile, body map[string]interface{}) string {
	candidates := []string{
		stringValueFromAny(body["ratio"]),
		stringValueFromAny(body["aspect_ratio"]),
		profile.Ratio,
		defaultVolcengineRatio,
	}
	for _, candidate := range candidates {
		switch strings.TrimSpace(candidate) {
		case "16:9", "9:16", "4:3", "3:4":
			return strings.TrimSpace(candidate)
		}
	}
	return defaultVolcengineRatio
}

func resolveVolcengineDurationMode(profile *aiVideoProfile, body map[string]interface{}) string {
	for _, candidate := range []string{
		stringValueFromAny(body["duration_mode"]),
		stringValueFromAny(body["duration"]),
	} {
		if normalized := normalizeVolcengineDurationMode(candidate); normalized != "" {
			return normalized
		}
	}
	if durationSeconds := parseOptionalInt(body["duration_seconds"]); durationSeconds != nil {
		return durationSecondsToVolcengineMode(*durationSeconds)
	}
	if durationSeconds := parseOptionalInt(body["duration"]); durationSeconds != nil {
		return durationSecondsToVolcengineMode(*durationSeconds)
	}
	if normalized := normalizeVolcengineDurationMode(profile.DurationMode); normalized != "" {
		return normalized
	}
	return durationSecondsToVolcengineMode(profile.Duration)
}

func durationSecondsToVolcengineMode(durationSeconds int) string {
	if durationSeconds <= 15 {
		return "～15s"
	}
	if durationSeconds <= 30 {
		return "～30s"
	}
	return "40～60s"
}

func normalizeVolcengineDurationMode(value string) string {
	value = strings.TrimSpace(value)
	switch value {
	case "～15s", "~15s", "15s", "0～15s", "0~15s":
		return "～15s"
	case "～30s", "~30s", "30s", "15～30s", "15~30s":
		return "～30s"
	case "40～60s", "40~60s", "60s":
		return "40～60s"
	default:
		return ""
	}
}

func resolveVolcengineLanguage(profile *aiVideoProfile, body map[string]interface{}) string {
	return firstNonEmpty(stringValueFromAny(body["language"]), profile.Language, defaultVolcengineLanguage)
}

func resolveVolcengineWatermark(profile *aiVideoProfile, body map[string]interface{}) bool {
	if value, ok := body["enable_watermark"]; ok {
		return boolValueFromAny(value, profile.EnableWatermark)
	}
	return profile.EnableWatermark
}

func boolValueFromAny(value interface{}, fallback bool) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		switch strings.ToLower(strings.TrimSpace(typed)) {
		case "1", "true", "yes", "y", "on":
			return true
		case "0", "false", "no", "n", "off":
			return false
		default:
			return fallback
		}
	case int:
		return typed != 0
	case int64:
		return typed != 0
	case float64:
		return typed != 0
	default:
		return fallback
	}
}

func buildVideoGenerationPayload(
	app *bootstrap.Application,
	profile *aiVideoProfile,
	prompt string,
	body map[string]interface{},
	imageInputs []string,
) (map[string]interface{}, error) {
	imageBase64s := make([]string, 0, len(imageInputs))
	for _, imageInput := range imageInputs {
		resolved, err := resolveImageAsBase64(app, imageInput)
		if err != nil {
			return nil, err
		}
		if resolved != "" {
			imageBase64s = append(imageBase64s, resolved)
		}
	}

	duration := parseIntWithDefault(body["duration_seconds"], parseIntWithDefault(body["duration"], profile.Duration))
	if duration <= 0 {
		duration = 5
	}
	sampleCount := parseIntWithDefault(body["sample_count"], parseIntWithDefault(body["n"], 1))
	if sampleCount <= 0 {
		sampleCount = 1
	}
	aspectRatio := strings.TrimSpace(stringValueFromAny(body["aspect_ratio"]))
	if aspectRatio == "" {
		aspectRatio = strings.TrimSpace(stringValueFromAny(body["ratio"]))
	}
	if aspectRatio == "" {
		aspectRatio = "9:16"
	}

	apiURL := strings.TrimRight(strings.TrimSpace(profile.APIURL), "/")
	if strings.HasSuffix(strings.ToLower(apiURL), "/contents/generations/tasks") {
		content := []map[string]interface{}{
			{"type": "text", "text": prompt},
		}
		for _, imageBase64 := range imageBase64s {
			content = append(content, map[string]interface{}{
				"type": "image_url",
				"image_url": map[string]interface{}{
					"url": "data:image/jpeg;base64," + imageBase64,
				},
			})
		}

		payload := map[string]interface{}{
			"model":        profile.Model,
			"content":      content,
			"ratio":        aspectRatio,
			"aspect_ratio": aspectRatio,
			"duration":     duration,
		}
		if value, ok := body["generate_audio"]; ok {
			payload["generate_audio"] = value
		}
		if resolution := strings.TrimSpace(stringValueFromAny(body["resolution"])); resolution != "" {
			payload["resolution"] = resolution
		}
		if seed := parseOptionalInt(body["seed"]); seed != nil {
			payload["seed"] = *seed
		}
		return payload, nil
	}

	payload := map[string]interface{}{
		"width":           1536,
		"height":          2720,
		"model":           profile.Model,
		"prompt":          prompt,
		"filePaths":       []string{},
		"durationSeconds": duration,
		"sampleCount":     sampleCount,
		"aspectRatio":     aspectRatio,
		"aspect_ratio":    aspectRatio,
		"parameters": map[string]interface{}{
			"aspectRatio":     aspectRatio,
			"durationSeconds": duration,
			"resolution":      "1080p",
		},
	}
	if len(imageBase64s) > 0 {
		dataURLs := make([]string, 0, len(imageBase64s))
		for _, imageBase64 := range imageBase64s {
			dataURLs = append(dataURLs, "data:image/jpeg;base64,"+imageBase64)
		}
		payload["image"] = dataURLs[0]
		payload["images"] = dataURLs
		payload["imageBase64"] = imageBase64s[0]
		payload["imageBase64s"] = imageBase64s
	}
	if resolution := strings.TrimSpace(stringValueFromAny(body["resolution"])); resolution != "" {
		payload["resolution"] = resolution
		if parameters, ok := payload["parameters"].(map[string]interface{}); ok {
			parameters["resolution"] = resolution
		}
	}
	if negativePrompt := strings.TrimSpace(stringValueFromAny(body["negative_prompt"])); negativePrompt != "" {
		payload["negativePrompt"] = negativePrompt
	}
	if seed := parseOptionalInt(body["seed"]); seed != nil {
		payload["seed"] = *seed
	}
	if generateAudio, ok := body["generate_audio"]; ok {
		payload["generateAudio"] = generateAudio
	}
	return payload, nil
}

func parseIntWithDefault(value interface{}, fallback int) int {
	if value == nil {
		return fallback
	}
	parsed, err := coerceInt(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func parseOptionalInt(value interface{}) *int {
	if value == nil {
		return nil
	}
	parsed, err := coerceInt(value)
	if err != nil {
		return nil
	}
	return &parsed
}

func resolveImageAsBase64(app *bootstrap.Application, imageRef string) (string, error) {
	imageRef = strings.TrimSpace(imageRef)
	if imageRef == "" {
		return "", nil
	}

	if strings.HasPrefix(imageRef, "data:") {
		parts := strings.SplitN(imageRef, ";base64,", 2)
		if len(parts) == 2 {
			return parts[1], nil
		}
		return "", fmt.Errorf("invalid data url image")
	}

	mediaPrefix := strings.TrimRight(app.Config.Storage.MediaURL, "/") + "/"
	if strings.Contains(imageRef, "/media/") || strings.HasPrefix(imageRef, mediaPrefix) {
		parsed, err := url.Parse(imageRef)
		if err == nil && parsed.Path != "" {
			imageRef = parsed.Path
		}
		relative := strings.TrimPrefix(imageRef, mediaPrefix)
		relative = strings.TrimPrefix(relative, "/media/")
		fullPath := filepath.Join(storage.MediaRoot(app.Config), filepath.FromSlash(relative))
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return "", fmt.Errorf("failed to read local image: %w", err)
		}
		return base64.StdEncoding.EncodeToString(data), nil
	}

	resp, err := http.Get(imageRef)
	if err != nil {
		return "", fmt.Errorf("failed to fetch image: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("failed to fetch image: status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read image response: %w", err)
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

func doJSONRequest(targetURL, apiKey string, payload map[string]interface{}, timeout time.Duration) (map[string]interface{}, int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}

	req, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}

	var parsed map[string]interface{}
	if len(bytes.TrimSpace(respBytes)) == 0 {
		parsed = map[string]interface{}{}
	} else if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("upstream returned non-json response")
	}

	if resp.StatusCode >= 400 {
		return parsed, resp.StatusCode, fmt.Errorf(stringValueFromAny(parsed["error"]))
	}
	return parsed, resp.StatusCode, nil
}

func doGETJSONRequest(targetURL, apiKey string, timeout time.Duration) (map[string]interface{}, int, error) {
	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}

	var parsed map[string]interface{}
	if len(bytes.TrimSpace(respBytes)) == 0 {
		parsed = map[string]interface{}{}
	} else if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("upstream returned non-json response")
	}

	if resp.StatusCode >= 400 {
		return parsed, resp.StatusCode, fmt.Errorf(stringValueFromAny(parsed["error"]))
	}
	return parsed, resp.StatusCode, nil
}

func doVolcengineJSONRequest(profile *aiVideoProfile, action string, payload map[string]interface{}, timeout time.Duration) (map[string]interface{}, int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}

	targetURL := buildVolcengineActionURL(profile.APIURL, action, profile.APIVersion)
	req, err := newVolcengineSignedJSONRequest(http.MethodPost, targetURL, profile, body)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}

	var parsed map[string]interface{}
	if len(bytes.TrimSpace(respBytes)) == 0 {
		parsed = map[string]interface{}{}
	} else if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("volcengine returned non-json response")
	}

	if resp.StatusCode >= 400 {
		return parsed, resp.StatusCode, fmt.Errorf("volcengine request failed: %s", volcengineMessage(parsed))
	}
	return parsed, resp.StatusCode, nil
}

func newVolcengineSignedJSONRequest(method, targetURL string, profile *aiVideoProfile, body []byte) (*http.Request, error) {
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, err
	}
	if parsedURL.Path == "" {
		parsedURL.Path = "/"
	}

	req, err := http.NewRequest(method, parsedURL.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	payloadHash := sha256Hex(body)
	now := time.Now().UTC()
	xDate := now.Format("20060102T150405Z")
	shortDate := now.Format("20060102")
	region := firstNonEmpty(profile.Region, defaultVolcengineRegion)
	service := firstNonEmpty(profile.Service, defaultVolcengineService)
	host := parsedURL.Host
	canonicalURI := parsedURL.EscapedPath()
	if canonicalURI == "" {
		canonicalURI = "/"
	}
	canonicalQuery := parsedURL.Query().Encode()
	signedHeaders := "content-type;host;x-content-sha256;x-date"
	canonicalHeaders := strings.Join([]string{
		"content-type:application/json",
		"host:" + host,
		"x-content-sha256:" + payloadHash,
		"x-date:" + xDate,
		"",
	}, "\n")
	canonicalRequest := strings.Join([]string{
		method,
		canonicalURI,
		canonicalQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	credentialScope := strings.Join([]string{shortDate, region, service, "request"}, "/")
	stringToSign := strings.Join([]string{
		"HMAC-SHA256",
		xDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")
	signature := hex.EncodeToString(hmacSHA256(volcengineSigningKey(profile.SecretKey, shortDate, region, service), []byte(stringToSign)))
	authorization := fmt.Sprintf(
		"HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		resolveVolcengineAccessKey(profile),
		credentialScope,
		signedHeaders,
		signature,
	)

	req.Header.Set("Authorization", authorization)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Date", xDate)
	req.Header.Set("X-Content-Sha256", payloadHash)
	return req, nil
}

func buildVolcengineActionURL(apiURL, action, version string) string {
	apiURL = firstNonEmpty(strings.TrimSpace(apiURL), defaultVolcengineAPIURL)
	action = firstNonEmpty(strings.TrimSpace(action), defaultVolcengineSubmitAction)
	version = firstNonEmpty(strings.TrimSpace(version), defaultVolcengineAPIVersion)

	parsedURL, err := url.Parse(apiURL)
	if err != nil {
		separator := "?"
		if strings.Contains(apiURL, "?") {
			separator = "&"
		}
		return apiURL + separator + "Action=" + url.QueryEscape(action) + "&Version=" + url.QueryEscape(version)
	}
	query := parsedURL.Query()
	query.Set("Action", action)
	query.Set("Version", version)
	parsedURL.RawQuery = query.Encode()
	return parsedURL.String()
}

func resolveVolcengineAccessKey(profile *aiVideoProfile) string {
	if profile == nil {
		return ""
	}
	return firstNonEmpty(profile.AccessKey, profile.APIKey)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func volcengineSigningKey(secretKey, shortDate, region, service string) []byte {
	dateKey := hmacSHA256([]byte(secretKey), []byte(shortDate))
	regionKey := hmacSHA256(dateKey, []byte(region))
	serviceKey := hmacSHA256(regionKey, []byte(service))
	return hmacSHA256(serviceKey, []byte("request"))
}

func hmacSHA256(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(data)
	return mac.Sum(nil)
}

func volcengineMessage(result map[string]interface{}) string {
	if result == nil {
		return "empty response"
	}
	code := strings.TrimSpace(stringValueFromAny(result["code"]))
	message := firstNonEmpty(
		stringValueFromAny(result["message"]),
		stringValueFromAny(result["error"]),
		stringValueFromAny(result["error_msg"]),
		stringValueFromAny(result["msg"]),
	)
	if code != "" && message != "" {
		return fmt.Sprintf("code %s: %s", code, message)
	}
	if message != "" {
		return message
	}
	if code != "" {
		return "code " + code
	}
	return "unknown upstream error"
}

func parseJSONStringObject(value string) map[string]interface{} {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(value), &parsed); err != nil {
		return nil
	}
	return parsed
}

func mapVolcengineTaskStatus(statusValue, videoURL string) string {
	statusValue = strings.ToLower(strings.TrimSpace(statusValue))
	if strings.TrimSpace(videoURL) != "" {
		return "completed"
	}
	switch statusValue {
	case "processing", "generating":
		return "processing"
	case "in_queue", "queued", "pending":
		return "queued"
	case "done":
		return "completed"
	case "not_found", "expired", "failed", "error":
		return "failed"
	default:
		if statusValue == "" {
			return "queued"
		}
		return statusValue
	}
}

func normalizeTaskID(result map[string]interface{}) string {
	if data, ok := result["data"].(map[string]interface{}); ok {
		if taskID := strings.TrimSpace(stringValueFromAny(data["task_id"])); taskID != "" {
			return taskID
		}
		if taskID := strings.TrimSpace(stringValueFromAny(data["id"])); taskID != "" {
			return taskID
		}
	}
	if metadata, ok := result["metadata"].(map[string]interface{}); ok {
		if taskID := strings.TrimSpace(stringValueFromAny(metadata["task_id"])); taskID != "" {
			return taskID
		}
		if taskID := strings.TrimSpace(stringValueFromAny(metadata["id"])); taskID != "" {
			return taskID
		}
	}
	if taskID := strings.TrimSpace(stringValueFromAny(result["task_id"])); taskID != "" {
		return taskID
	}
	return strings.TrimSpace(stringValueFromAny(result["id"]))
}

func responseContainsVideoData(result map[string]interface{}) bool {
	return len(normalizeVideoItems(result)) > 0
}

func responseHasVideoURL(response map[string]interface{}) bool {
	if response == nil {
		return false
	}
	if extractVideoURL(response) != "" {
		return true
	}
	if content, ok := response["content"].(map[string]interface{}); ok {
		if firstNonEmpty(
			stringValueFromAny(content["video_url"]),
			stringValueFromAny(content["url"]),
		) != "" {
			return true
		}
	}
	return len(normalizeVideoItems(response)) > 0
}

func responseRank(response map[string]interface{}) int {
	if response == nil {
		return 0
	}
	if responseHasVideoURL(response) {
		return 3
	}
	if isVideoTaskSuccessStatus(stringValueFromAny(response["status"])) {
		return 2
	}
	if strings.TrimSpace(stringValueFromAny(response["status"])) != "" {
		return 1
	}
	return 0
}

func normalizeVideoItems(result map[string]interface{}) []map[string]interface{} {
	if directURL := extractVideoURL(result); directURL != "" {
		item := map[string]interface{}{}
		for key, value := range result {
			item[key] = value
		}
		item["url"] = directURL
		if _, exists := item["video_url"]; !exists {
			item["video_url"] = directURL
		}
		return []map[string]interface{}{item}
	}

	candidates := []interface{}{
		result["data"],
		result["videos"],
		result["content"],
		result["metadata"],
	}

	for _, candidate := range candidates {
		items := normalizeVideoCandidate(candidate)
		if len(items) > 0 {
			return items
		}
	}
	return nil
}

func normalizeVideoCollection(result map[string]interface{}) []map[string]interface{} {
	if result == nil {
		return nil
	}
	candidates := []interface{}{
		result["videos"],
		result["data"],
		result["content"],
		result["metadata"],
	}
	for _, candidate := range candidates {
		items := normalizeVideoCandidate(candidate)
		if len(items) > 0 {
			return items
		}
	}
	if directURL := extractVideoURL(result); directURL != "" {
		item := map[string]interface{}{}
		for key, value := range result {
			item[key] = value
		}
		item["url"] = directURL
		if _, exists := item["video_url"]; !exists {
			item["video_url"] = directURL
		}
		return []map[string]interface{}{item}
	}
	return nil
}

func singleVideoItemsFromResponse(response map[string]interface{}) []map[string]interface{} {
	items := normalizeVideoCollection(response)
	if len(items) == 0 {
		return nil
	}
	taskID := firstNonEmpty(
		stringValueFromAny(response["task_id"]),
		stringValueFromAny(response["id"]),
	)
	items = ensureVideoItemsTaskID(items, taskID)
	if taskID == "" || len(items) == 1 {
		return items
	}

	filtered := make([]map[string]interface{}, 0, 1)
	for _, item := range items {
		if videoMatchesTask(item, taskID) {
			filtered = append(filtered, item)
		}
	}
	if len(filtered) > 0 {
		return filtered
	}
	return items
}

func ensureVideoItemsTaskID(items []map[string]interface{}, taskID string) []map[string]interface{} {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return items
	}
	out := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		next := copyStringMap(item)
		if firstNonEmpty(
			stringValueFromAny(next["task_id"]),
			stringValueFromAny(next["id"]),
		) == "" {
			next["task_id"] = taskID
			next["id"] = taskID
		}
		out = append(out, next)
	}
	return out
}

func extractVideoURL(result map[string]interface{}) string {
	if result == nil {
		return ""
	}
	return firstNonEmpty(
		strings.TrimSpace(stringValueFromAny(result["video_url"])),
		strings.TrimSpace(stringValueFromAny(result["url"])),
		strings.TrimSpace(stringValueFromAny(result["output_url"])),
		strings.TrimSpace(stringValueFromAny(result["download_url"])),
		strings.TrimSpace(stringValueFromAny(result["downloadUrl"])),
		strings.TrimSpace(stringValueFromAny(result["videoUrl"])),
	)
}

func normalizeVideoCandidate(candidate interface{}) []map[string]interface{} {
	switch typed := candidate.(type) {
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil
		}
		return []map[string]interface{}{{"url": typed}}
	case []string:
		out := make([]map[string]interface{}, 0, len(typed))
		for _, item := range typed {
			out = append(out, normalizeVideoCandidate(item)...)
		}
		return out
	case []map[string]interface{}:
		out := make([]map[string]interface{}, 0, len(typed))
		for _, item := range typed {
			out = append(out, normalizeVideoCandidate(item)...)
		}
		return out
	case []interface{}:
		out := make([]map[string]interface{}, 0, len(typed))
		for _, item := range typed {
			out = append(out, normalizeVideoCandidate(item)...)
		}
		return out
	case map[string]interface{}:
		if directURL := firstNonEmpty(
			strings.TrimSpace(stringValueFromAny(typed["url"])),
			strings.TrimSpace(stringValueFromAny(typed["video_url"])),
			strings.TrimSpace(stringValueFromAny(typed["output_url"])),
			strings.TrimSpace(stringValueFromAny(typed["download_url"])),
			strings.TrimSpace(stringValueFromAny(typed["downloadUrl"])),
			strings.TrimSpace(stringValueFromAny(typed["videoUrl"])),
		); directURL != "" {
			item := map[string]interface{}{}
			for key, value := range typed {
				item[key] = value
			}
			item["url"] = directURL
			if _, exists := item["video_url"]; !exists {
				item["video_url"] = directURL
			}
			return []map[string]interface{}{item}
		}

		for _, nestedKey := range []string{"videos", "data", "content", "metadata", "result", "output", "task_result", "links"} {
			if nested, ok := typed[nestedKey]; ok {
				items := normalizeVideoCandidate(nested)
				if len(items) > 0 {
					return items
				}
			}
		}
	}
	return nil
}

func isVideoTaskTerminalStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "success", "succeeded", "completed", "done", "finished", "failed", "error", "cancelled", "canceled":
		return true
	default:
		return false
	}
}

func isVideoTaskSuccessStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "success", "succeeded", "completed", "done", "finished":
		return true
	default:
		return false
	}
}

func extractVideoTaskStatus(result map[string]interface{}) string {
	candidates := []string{
		stringValueFromAny(result["status"]),
		stringValueFromAny(result["state"]),
	}

	for _, nestedKey := range []string{"data", "content", "metadata"} {
		nested, ok := result[nestedKey].(map[string]interface{})
		if !ok {
			continue
		}
		candidates = append(candidates,
			stringValueFromAny(nested["status"]),
			stringValueFromAny(nested["state"]),
		)
	}

	for _, candidate := range candidates {
		if strings.TrimSpace(candidate) != "" {
			return strings.ToLower(strings.TrimSpace(candidate))
		}
	}

	for _, nestedKey := range []string{"result", "output", "task_result"} {
		if nested, ok := result[nestedKey].(map[string]interface{}); ok {
			for _, key := range []string{"status", "state", "task_status"} {
				if value := strings.TrimSpace(stringValueFromAny(nested[key])); value != "" {
					return strings.ToLower(value)
				}
			}
		}
	}
	return ""
}

func mapValue(value interface{}) map[string]interface{} {
	if value == nil {
		return map[string]interface{}{}
	}
	if typed, ok := value.(map[string]interface{}); ok {
		return typed
	}
	return map[string]interface{}{}
}

func buildVideoProviderPayload(profile *aiVideoProfile) gin.H {
	return gin.H{
		"id":                    settingsdomain.DefaultVideoProviderSettingKey,
		"name":                  firstNonEmpty(profile.Name, "Database Video Profile"),
		"provider_type":         "image2video",
		"provider_type_display": "Video",
		"model_name":            profile.Model,
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func buildVideoTaskStatusURLs(profile *aiVideoProfile, taskID string) []string {
	apiURL := strings.TrimSpace(profile.APIURL)
	if apiURL == "" || strings.TrimSpace(taskID) == "" {
		return nil
	}

	candidates := []string{
		buildVideoTaskQueryURL(apiURL, taskID),
	}
	candidates = append(candidates, taskStatusURLOverrides(profile, taskID)...)
	parsed, err := url.Parse(apiURL)
	if err != nil {
		candidates = append(candidates, strings.TrimRight(apiURL, "/")+"/"+taskID)
		return dedupeURLs(candidates)
	}

	baseOrigin := strings.TrimRight(parsed.Scheme+"://"+parsed.Host, "/")
	path := strings.TrimRight(parsed.Path, "/")
	candidates = append(candidates,
		baseOrigin+"/volc/v1/contents/generations/tasks/"+taskID,
		baseOrigin+"/v1/video/tasks/"+taskID,
		baseOrigin+"/v1/videos/tasks/"+taskID,
		baseOrigin+"/v1/tasks/"+taskID,
		baseOrigin+path+"/"+taskID,
		baseOrigin+"/v1/video/generations/"+taskID,
		baseOrigin+"/v1/videos/generations/"+taskID,
		baseOrigin+"/v1/video/create/"+taskID,
	)

	if lastSlash := strings.LastIndex(path, "/"); lastSlash > 0 {
		parentPath := path[:lastSlash]
		candidates = append(candidates,
			baseOrigin+parentPath+"/tasks/"+taskID,
			baseOrigin+parentPath+"/generations/"+taskID,
		)
	}

	return dedupeURLs(candidates)
}

func buildVideoTaskQueryURL(apiURL, taskID string) string {
	apiURL = strings.TrimSpace(apiURL)
	taskID = strings.TrimSpace(taskID)
	if apiURL == "" || taskID == "" {
		return ""
	}

	parsed, err := url.Parse(apiURL)
	if err != nil {
		return strings.TrimRight(apiURL, "/") + "/v1/video/query?id=" + url.QueryEscape(taskID)
	}

	baseOrigin := strings.TrimRight(parsed.Scheme+"://"+parsed.Host, "/")
	return baseOrigin + "/v1/video/query?id=" + url.QueryEscape(taskID)
}

func taskStatusURLOverrides(profile *aiVideoProfile, taskID string) []string {
	if profile == nil || len(profile.Extra) == 0 {
		return nil
	}

	candidates := make([]string, 0)
	appendTemplate := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		raw = strings.ReplaceAll(raw, "{task_id}", taskID)
		raw = strings.ReplaceAll(raw, "%TASK_ID%", taskID)
		candidates = append(candidates, raw)
	}

	appendValue := func(value interface{}) {
		switch typed := value.(type) {
		case string:
			appendTemplate(typed)
		case []interface{}:
			for _, item := range typed {
				appendTemplate(stringValueFromAny(item))
			}
		}
	}

	appendValue(profile.Extra["task_status_url"])
	appendValue(profile.Extra["task_status_urls"])
	return candidates
}

func dedupeURLs(candidates []string) []string {
	seen := make(map[string]struct{}, len(candidates))
	out := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if _, ok := seen[candidate]; ok {
			continue
		}
		seen[candidate] = struct{}{}
		out = append(out, candidate)
	}
	return out
}

func localizeVideoItems(app *bootstrap.Application, items []map[string]interface{}, timeout time.Duration) ([]map[string]interface{}, bool, error) {
	if len(items) == 0 {
		return nil, false, nil
	}

	localized := make([]map[string]interface{}, 0, len(items))
	localizedAny := false
	var errors []string

	for _, item := range items {
		next := copyStringMap(item)
		sourceURL := firstNonEmpty(
			stringValueFromAny(next["url"]),
			stringValueFromAny(next["video_url"]),
			stringValueFromAny(next["output_url"]),
		)
		if sourceURL == "" {
			localized = append(localized, next)
			continue
		}

		if relativePath, ok := resolveExistingLocalVideoPath(app, sourceURL); ok {
			applyLocalizedVideoFields(next, sourceURL, relativePath, 0)
			localizedAny = true
			localized = append(localized, next)
			continue
		}

		relativePath, fileSize, err := downloadVideoToStorage(app, sourceURL, timeout)
		if err != nil {
			next["download_error"] = err.Error()
			errors = append(errors, err.Error())
			localized = append(localized, next)
			continue
		}

		applyLocalizedVideoFields(next, sourceURL, relativePath, fileSize)
		localizedAny = true
		localized = append(localized, next)
	}

	if len(errors) > 0 {
		return localized, localizedAny, fmt.Errorf(strings.Join(errors, "; "))
	}
	return localized, localizedAny, nil
}

func copyStringMap(source map[string]interface{}) map[string]interface{} {
	if source == nil {
		return map[string]interface{}{}
	}
	target := make(map[string]interface{}, len(source))
	for key, value := range source {
		target[key] = value
	}
	return target
}

func applyLocalizedVideoFields(item map[string]interface{}, sourceURL, relativePath string, fileSize int64) {
	localURL := storage.StorageVideoURL(relativePath)
	item["url"] = localURL
	item["video_url"] = localURL
	item["storage_path"] = relativePath
	item["original_url"] = sourceURL
	if _, exists := item["output_url"]; exists {
		item["output_url"] = localURL
	}
	if fileSize > 0 {
		item["file_size"] = fileSize
	}
}

func resolveExistingLocalVideoPath(app *bootstrap.Application, sourceURL string) (string, bool) {
	if app == nil || app.Config == nil {
		return "", false
	}

	if relativePath := storage.CleanStorageVideoRelativePath(sourceURL); relativePath != "" {
		if localVideoFileExists(app, relativePath) {
			return relativePath, true
		}
	}

	storagePrefix := strings.TrimRight(app.Config.Storage.StorageURL, "/") + "/" + strings.Trim(app.Config.Storage.VideoDir, "/") + "/"
	parsed, err := url.Parse(strings.TrimSpace(sourceURL))
	if err == nil && strings.HasPrefix(parsed.Path, storagePrefix) {
		relativePath := filepath.ToSlash(strings.TrimPrefix(parsed.Path, storagePrefix))
		relativePath = strings.TrimLeft(relativePath, "/")
		if relativePath != "" && localVideoFileExists(app, relativePath) {
			return relativePath, true
		}
	}

	return "", false
}

func localVideoFileExists(app *bootstrap.Application, relativePath string) bool {
	fullPath := filepath.Join(storage.VideoRoot(app.Config), filepath.FromSlash(relativePath))
	info, err := os.Stat(fullPath)
	return err == nil && !info.IsDir()
}

func downloadVideoToStorage(app *bootstrap.Application, sourceURL string, timeout time.Duration) (string, int64, error) {
	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequest(http.MethodGet, sourceURL, nil)
	if err != nil {
		return "", 0, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", 0, fmt.Errorf("download video failed: status %d", resp.StatusCode)
	}

	relativePath, fileHandle, err := createVideoStorageFile(app, sourceURL, resp.Header.Get("Content-Type"))
	if err != nil {
		return "", 0, err
	}
	defer fileHandle.Close()

	written, err := io.Copy(fileHandle, resp.Body)
	if err != nil {
		return "", 0, err
	}
	return relativePath, written, nil
}

func createVideoStorageFile(app *bootstrap.Application, sourceURL, contentType string) (string, *os.File, error) {
	now := time.Now()
	dateDir := now.Format(firstNonEmpty(app.Config.Storage.DateLayout, "2006-01-02"))
	targetDir := filepath.Join(storage.VideoRoot(app.Config), dateDir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return "", nil, err
	}

	filename := fmt.Sprintf("video_%s_%s%s", now.Format("20060102150405"), randomHex(6), detectVideoExtension(contentType, sourceURL))
	fullPath := filepath.Join(targetDir, filename)
	fileHandle, err := os.Create(fullPath)
	if err != nil {
		return "", nil, err
	}

	relativePath := filepath.ToSlash(filepath.Join(dateDir, filename))
	return relativePath, fileHandle, nil
}

func detectVideoExtension(contentType, sourceURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(sourceURL))
	if err == nil {
		if ext := strings.ToLower(filepath.Ext(parsed.Path)); ext != "" {
			return ext
		}
	}

	contentType = strings.ToLower(strings.TrimSpace(contentType))
	switch {
	case strings.Contains(contentType, "quicktime"):
		return ".mov"
	case strings.Contains(contentType, "webm"):
		return ".webm"
	case strings.Contains(contentType, "x-matroska"):
		return ".mkv"
	case strings.Contains(contentType, "ogg"):
		return ".ogv"
	case strings.Contains(contentType, "avi"):
		return ".avi"
	default:
		return ".mp4"
	}
}

func persistVideoStageResponse(app *bootstrap.Application, projectID string, response map[string]interface{}) (map[string]interface{}, error) {
	if app == nil || app.DB == nil || strings.TrimSpace(projectID) == "" || response == nil {
		return response, nil
	}

	stage := &projectdomain.ProjectStage{}
	if err := app.DB.
		Where("project_id = ? AND stage_type = ?", projectID, videoGenerationStageType).
		First(stage).Error; err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "record not found") {
			return response, err
		}
		stage = nil
	}

	mergedResponse, err := mergeVideoStageResponse(stage, response)
	if err != nil {
		return response, err
	}

	outputData := copyStringMap(mergedResponse)
	outputData["updated_at"] = time.Now().Format(time.RFC3339)
	encodedOutput, err := json.Marshal(outputData)
	if err != nil {
		return response, err
	}

	stageStatus, completedAt, errorMessage := stageStatusFromVideoResponse(mergedResponse)
	now := time.Now()
	if stage == nil {
		stage = &projectdomain.ProjectStage{
			ProjectID:    projectID,
			StageType:    videoGenerationStageType,
			Status:       stageStatus,
			OutputData:   encodedOutput,
			ErrorMessage: errorMessage,
			StartedAt:    &now,
			CompletedAt:  completedAt,
		}
		if err := app.DB.Create(stage).Error; err != nil {
			return response, err
		}
		if err := updateProjectStatusForVideoStage(app, projectID, stageStatus, completedAt); err != nil {
			return response, err
		}
		return mergedResponse, nil
	}

	updates := map[string]interface{}{
		"status":        stageStatus,
		"output_data":   encodedOutput,
		"error_message": errorMessage,
		"completed_at":  nil,
	}
	if stage.StartedAt == nil {
		updates["started_at"] = now
	}
	if completedAt != nil {
		updates["completed_at"] = *completedAt
	}

	if err := app.DB.Model(&projectdomain.ProjectStage{}).
		Where("project_id = ? AND stage_type = ?", projectID, videoGenerationStageType).
		Updates(updates).Error; err != nil {
		return response, err
	}
	if err := updateProjectStatusForVideoStage(app, projectID, stageStatus, completedAt); err != nil {
		return response, err
	}
	return mergedResponse, nil
}

func updateProjectStatusForVideoStage(app *bootstrap.Application, projectID, stageStatus string, completedAt *time.Time) error {
	if app == nil || app.DB == nil || strings.TrimSpace(projectID) == "" {
		return nil
	}

	updates := map[string]interface{}{}
	switch strings.ToLower(strings.TrimSpace(stageStatus)) {
	case "completed":
		finishedAt := time.Now()
		if completedAt != nil {
			finishedAt = *completedAt
		}
		updates["status"] = "completed"
		updates["completed_at"] = finishedAt
	case "failed":
		updates["status"] = "failed"
		updates["completed_at"] = nil
	case "processing", "queued", "pending", "running":
		updates["status"] = "processing"
		updates["completed_at"] = nil
	default:
		return nil
	}

	return app.DB.Model(&projectdomain.Project{}).
		Where("id = ?", projectID).
		Updates(updates).Error
}

func cachedCompletedVideoTaskResponse(app *bootstrap.Application, projectID, taskID string, profile *aiVideoProfile) map[string]interface{} {
	if app == nil || app.DB == nil || strings.TrimSpace(projectID) == "" || strings.TrimSpace(taskID) == "" {
		return nil
	}

	stage := &projectdomain.ProjectStage{}
	if err := app.DB.
		Where("project_id = ? AND stage_type = ?", projectID, "video_generation").
		First(stage).Error; err != nil {
		return nil
	}

	outputData, err := decodeStageOutputData(stage)
	if err != nil || outputData == nil {
		return nil
	}

	videos := normalizeVideoCollection(outputData)
	for _, video := range videos {
		if !videoMatchesTask(video, taskID) || !cachedVideoIsReusable(video) {
			continue
		}
		response := buildAggregatedVideoResponse(taskID, profile, outputData, videos)
		response["cached"] = true
		return response
	}
	return nil
}

func mergeVideoStageResponse(stage *projectdomain.ProjectStage, response map[string]interface{}) (map[string]interface{}, error) {
	outputData := map[string]interface{}{}
	if stage != nil {
		existing, err := decodeStageOutputData(stage)
		if err != nil {
			return nil, err
		}
		outputData = existing
	}
	if outputData == nil {
		outputData = map[string]interface{}{}
	}

	responseTaskID := videoStageTaskID(response)
	existingTaskID := videoStageTaskID(outputData)
	if responseTaskID != "" && existingTaskID != "" && responseTaskID != existingTaskID {
		clearStaleVideoTaskFields(outputData)
	}

	for key, value := range response {
		if key == "data" || key == "videos" || key == "content" || key == "video_url" {
			continue
		}
		outputData[key] = value
	}

	mergedVideos := mergeVideoItems(normalizeVideoCollection(outputData), singleVideoItemsFromResponse(response))
	if len(mergedVideos) > 0 {
		outputData["videos"] = mergedVideos
		outputData["data"] = mergedVideos
		currentTaskVideos := filterVideoItemsForTask(mergedVideos, responseTaskID)
		if len(currentTaskVideos) > 0 {
			outputData["content"] = map[string]interface{}{"video_url": stringValueFromAny(currentTaskVideos[0]["url"])}
		} else {
			delete(outputData, "content")
		}
		delete(outputData, "video_url")
		delete(outputData, "url")
		delete(outputData, "output_url")
	}

	return outputData, nil
}

func clearStaleVideoTaskFields(outputData map[string]interface{}) {
	for _, key := range []string{
		"content",
		"video_url",
		"url",
		"output_url",
		"upstream_data",
		"localized",
		"cached",
		"error",
		"message",
	} {
		delete(outputData, key)
	}
}

func decodeStageOutputData(stage *projectdomain.ProjectStage) (map[string]interface{}, error) {
	if stage == nil || len(bytes.TrimSpace(stage.OutputData)) == 0 {
		return map[string]interface{}{}, nil
	}

	var outputData map[string]interface{}
	if err := json.Unmarshal(stage.OutputData, &outputData); err != nil {
		return nil, err
	}
	if outputData == nil {
		outputData = map[string]interface{}{}
	}
	return outputData, nil
}

func buildAggregatedVideoResponse(taskID string, profile *aiVideoProfile, outputData map[string]interface{}, videos []map[string]interface{}) map[string]interface{} {
	response := copyStringMap(outputData)
	orderedVideos := mergeVideoItems(filterVideoItemsForTask(videos, taskID), nil)
	response["task_id"] = taskID
	response["status"] = "completed"
	response["model"] = profile.Model
	response["provider"] = buildVideoProviderPayload(profile)
	response["videos"] = orderedVideos
	response["data"] = orderedVideos
	if len(orderedVideos) > 0 {
		response["content"] = map[string]interface{}{"video_url": stringValueFromAny(orderedVideos[0]["url"])}
	} else {
		delete(response, "content")
	}
	delete(response, "video_url")
	delete(response, "url")
	delete(response, "output_url")
	return response
}

func filterVideoItemsForTask(items []map[string]interface{}, taskID string) []map[string]interface{} {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	filtered := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		if videoMatchesTask(item, taskID) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func mergeVideoItems(existingItems, newItems []map[string]interface{}) []map[string]interface{} {
	merged := make([]map[string]interface{}, 0, len(existingItems)+len(newItems))
	indexByKey := make(map[string]int)

	appendOrReplace := func(item map[string]interface{}) {
		if item == nil {
			return
		}
		next := copyStringMap(item)
		normalizeVideoSortFields(next)
		key := videoIdentityKey(next)
		if key == "" {
			key = fmt.Sprintf("__idx_%d", len(merged))
		}
		if existingIndex, ok := indexByKey[key]; ok {
			merged[existingIndex] = next
			return
		}
		indexByKey[key] = len(merged)
		merged = append(merged, next)
	}

	for _, item := range existingItems {
		appendOrReplace(item)
	}
	for _, item := range newItems {
		appendOrReplace(item)
	}

	sort.SliceStable(merged, func(i, j int) bool {
		left := videoSortTimestamp(merged[i])
		right := videoSortTimestamp(merged[j])
		if left == right {
			return stringValueFromAny(merged[i]["url"]) > stringValueFromAny(merged[j]["url"])
		}
		return left > right
	})

	return merged
}

func normalizeVideoSortFields(item map[string]interface{}) {
	if item == nil {
		return
	}
	if taskID := firstNonEmpty(
		stringValueFromAny(item["task_id"]),
		stringValueFromAny(item["id"]),
	); taskID != "" {
		item["task_id"] = taskID
		if _, exists := item["id"]; !exists {
			item["id"] = taskID
		}
	}
	if item["created_at"] == nil || strings.TrimSpace(stringValueFromAny(item["created_at"])) == "" {
		if timestamp := statusUpdateUnixMillis(item); timestamp > 0 {
			item["created_at"] = time.UnixMilli(timestamp).UTC().Format(time.RFC3339)
		} else if generatedAt := strings.TrimSpace(stringValueFromAny(item["generated_at"])); generatedAt != "" {
			item["created_at"] = generatedAt
		}
	}
	if item["generated_at"] == nil || strings.TrimSpace(stringValueFromAny(item["generated_at"])) == "" {
		if createdAt := strings.TrimSpace(stringValueFromAny(item["created_at"])); createdAt != "" {
			item["generated_at"] = createdAt
		}
	}
}

func videoIdentityKey(item map[string]interface{}) string {
	if item == nil {
		return ""
	}
	if taskID := firstNonEmpty(
		stringValueFromAny(item["task_id"]),
		stringValueFromAny(item["id"]),
	); taskID != "" {
		return "task:" + taskID
	}
	if originalURL := strings.TrimSpace(stringValueFromAny(item["original_url"])); originalURL != "" {
		return "original:" + originalURL
	}
	if urlValue := firstNonEmpty(
		stringValueFromAny(item["url"]),
		stringValueFromAny(item["video_url"]),
		stringValueFromAny(item["output_url"]),
	); urlValue != "" {
		return "url:" + urlValue
	}
	return ""
}

func videoMatchesTask(item map[string]interface{}, taskID string) bool {
	taskID = strings.TrimSpace(taskID)
	if item == nil || taskID == "" {
		return false
	}
	return firstNonEmpty(
		stringValueFromAny(item["task_id"]),
		stringValueFromAny(item["id"]),
	) == taskID
}

func cachedVideoIsReusable(item map[string]interface{}) bool {
	return firstNonEmpty(
		stringValueFromAny(item["url"]),
		stringValueFromAny(item["video_url"]),
		stringValueFromAny(item["output_url"]),
	) != ""
}

func videoSortTimestamp(item map[string]interface{}) int64 {
	if timestamp := statusUpdateUnixMillis(item); timestamp > 0 {
		return timestamp
	}
	for _, key := range []string{"created_at", "generated_at", "updated_at"} {
		if parsed, ok := parseVideoTimeMillis(stringValueFromAny(item[key])); ok {
			return parsed
		}
	}
	return 0
}

func statusUpdateUnixMillis(item map[string]interface{}) int64 {
	if item == nil {
		return 0
	}
	value := item["status_update_time"]
	switch typed := value.(type) {
	case int:
		return int64(typed)
	case int64:
		return typed
	case float64:
		return int64(typed)
	case json.Number:
		parsed, _ := typed.Int64()
		return parsed
	default:
		parsed, err := coerceInt(value)
		if err == nil {
			return int64(parsed)
		}
	}
	return 0
}

func parseVideoTimeMillis(value string) (int64, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed.UnixMilli(), true
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UnixMilli(), true
	}
	return 0, false
}

func stageStatusFromVideoResponse(response map[string]interface{}) (string, *time.Time, string) {
	statusValue := strings.ToLower(strings.TrimSpace(stringValueFromAny(response["status"])))
	errorMessage := firstNonEmpty(
		stringValueFromAny(response["error"]),
		stringValueFromAny(response["message"]),
	)

	switch statusValue {
	case "success", "succeeded", "completed", "done", "finished":
		now := time.Now()
		return "completed", &now, ""
	case "failed", "error", "cancelled", "canceled":
		return "failed", nil, errorMessage
	case "queued", "pending", "running", "processing", "in_progress":
		return "processing", nil, ""
	default:
		if len(normalizeVideoItems(response)) > 0 {
			now := time.Now()
			return "completed", &now, ""
		}
		return "processing", nil, ""
	}
}
