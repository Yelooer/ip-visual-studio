package handler

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"videoBackend/internal/bootstrap"
	"videoBackend/internal/database"
	settingsdomain "videoBackend/internal/domain/settings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	videoProviderTypeGeneric    = "generic"
	videoProviderTypeVolcengine = "volcengine"

	defaultVolcengineAPIURL         = "https://visual.volcengineapi.com"
	defaultVolcengineRequestKey     = "pippit_iv2v_v20_cvtob_with_vinput"
	defaultVolcengineRegion         = "cn-north-1"
	defaultVolcengineService        = "cv"
	defaultVolcengineAPIVersion     = "2022-08-31"
	defaultVolcengineSubmitAction   = "CVSync2AsyncSubmitTask"
	defaultVolcengineQueryAction    = "CVSync2AsyncGetResult"
	defaultVolcengineRatio          = "9:16"
	defaultVolcengineDurationMode   = "～15s"
	defaultVolcengineLanguage       = "Chinese"
	defaultVolcengineRequestTimeout = 600
)

type videoProviderSettingPayload struct {
	APIURL                string `json:"api_url"`
	APIKey                string `json:"api_key"`
	ProviderType          string `json:"provider_type"`
	AccessKey             string `json:"access_key"`
	SecretKey             string `json:"secret_key"`
	ModelName             string `json:"model_name"`
	DurationSeconds       int    `json:"duration_seconds"`
	RequestTimeoutSeconds int    `json:"request_timeout_seconds"`
	TaskStatusURL         string `json:"task_status_url"`
	PublicBaseURL         string `json:"public_base_url"`
	Region                string `json:"region"`
	Service               string `json:"service"`
	RequestKey            string `json:"request_key"`
	APIVersion            string `json:"api_version"`
	SubmitAction          string `json:"submit_action"`
	QueryAction           string `json:"query_action"`
	Ratio                 string `json:"ratio"`
	DurationMode          string `json:"duration_mode"`
	Language              string `json:"language"`
	EnableWatermark       bool   `json:"enable_watermark"`
}

func GetVideoProviderSetting(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		setting, err := ensureVideoProviderSetting(app)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, serializeVideoProviderSetting(setting))
	}
}

func UpdateVideoProviderSetting(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload videoProviderSettingPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		setting, err := ensureVideoProviderSetting(app)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		setting.ProviderType = normalizeVideoProviderType(firstNonEmpty(payload.ProviderType, setting.ProviderType))
		setting.APIURL = strings.TrimSpace(payload.APIURL)
		setting.APIKey = strings.TrimSpace(payload.APIKey)
		setting.AccessKey = strings.TrimSpace(payload.AccessKey)
		setting.SecretKey = strings.TrimSpace(payload.SecretKey)
		setting.ModelName = strings.TrimSpace(payload.ModelName)
		setting.TaskStatusURL = strings.TrimSpace(payload.TaskStatusURL)
		setting.PublicBaseURL = strings.TrimSpace(payload.PublicBaseURL)
		setting.Region = strings.TrimSpace(payload.Region)
		setting.Service = strings.TrimSpace(payload.Service)
		setting.RequestKey = strings.TrimSpace(payload.RequestKey)
		setting.APIVersion = strings.TrimSpace(payload.APIVersion)
		setting.SubmitAction = strings.TrimSpace(payload.SubmitAction)
		setting.QueryAction = strings.TrimSpace(payload.QueryAction)
		setting.Ratio = strings.TrimSpace(payload.Ratio)
		setting.DurationMode = strings.TrimSpace(payload.DurationMode)
		setting.Language = strings.TrimSpace(payload.Language)
		setting.EnableWatermark = payload.EnableWatermark
		if payload.DurationSeconds > 0 {
			setting.DurationSeconds = payload.DurationSeconds
		} else {
			setting.DurationSeconds = 0
		}
		if payload.RequestTimeoutSeconds > 0 {
			setting.RequestTimeoutSeconds = payload.RequestTimeoutSeconds
		} else {
			setting.RequestTimeoutSeconds = 0
		}
		applyVideoProviderSettingDefaults(setting)

		if err := validateVideoProviderSetting(setting); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := app.DB.Save(setting).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, serializeVideoProviderSetting(setting))
	}
}

func ensureVideoProviderSetting(app *bootstrap.Application) (*settingsdomain.VideoProviderSetting, error) {
	return ensureVideoProviderSettingWithMigration(app, true)
}

func ensureVideoProviderSettingWithMigration(app *bootstrap.Application, allowMigration bool) (*settingsdomain.VideoProviderSetting, error) {
	if app == nil || app.DB == nil {
		return nil, errors.New("mysql db is nil")
	}

	setting := &settingsdomain.VideoProviderSetting{}
	err := app.DB.Where("config_key = ?", settingsdomain.DefaultVideoProviderSettingKey).First(setting).Error
	if database.IsMissingTableError(err) && allowMigration {
		if migrateErr := database.EnsureVideoProviderSettingsTable(app.DB); migrateErr != nil {
			return nil, migrateErr
		}
		return ensureVideoProviderSettingWithMigration(app, false)
	}
	if err == nil {
		applyVideoProviderSettingDefaults(setting)
		return setting, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	setting = buildSeedVideoProviderSetting(app)
	if createErr := app.DB.Create(setting).Error; createErr != nil {
		if database.IsMissingTableError(createErr) && allowMigration {
			if migrateErr := database.EnsureVideoProviderSettingsTable(app.DB); migrateErr != nil {
				return nil, migrateErr
			}
			return ensureVideoProviderSettingWithMigration(app, false)
		}
		return nil, createErr
	}
	return setting, nil
}

func buildSeedVideoProviderSetting(app *bootstrap.Application) *settingsdomain.VideoProviderSetting {
	setting := &settingsdomain.VideoProviderSetting{
		ConfigKey: settingsdomain.DefaultVideoProviderSettingKey,
	}
	applyDefaultVolcengineVideoProviderSetting(setting, true)
	return setting
}

func applyVideoProviderSettingDefaults(setting *settingsdomain.VideoProviderSetting) {
	if setting == nil {
		return
	}
	if strings.TrimSpace(setting.ConfigKey) == "" {
		setting.ConfigKey = settingsdomain.DefaultVideoProviderSettingKey
	}
	overwriteLegacyEndpoint := !strings.Contains(strings.ToLower(strings.TrimSpace(setting.APIURL)), "visual.volcengineapi.com")
	applyDefaultVolcengineVideoProviderSetting(setting, overwriteLegacyEndpoint)
}

func applyDefaultVolcengineVideoProviderSetting(setting *settingsdomain.VideoProviderSetting, overwrite bool) {
	if setting == nil {
		return
	}
	setting.ProviderType = videoProviderTypeVolcengine
	applyStringDefault(&setting.APIURL, defaultVolcengineAPIURL, overwrite)
	applyStringDefaultIfValue(&setting.APIKey, envDefaultVolcengineAccessKey(), overwrite)
	applyStringDefaultIfValue(&setting.AccessKey, envDefaultVolcengineAccessKey(), overwrite)
	applyStringDefaultIfValue(&setting.SecretKey, envDefaultVolcengineSecretKey(), overwrite)
	applyStringDefault(&setting.ModelName, defaultVolcengineRequestKey, overwrite)
	applyStringDefault(&setting.RequestKey, defaultVolcengineRequestKey, overwrite)
	applyStringDefault(&setting.Ratio, defaultVolcengineRatio, overwrite)
	applyStringDefault(&setting.DurationMode, defaultVolcengineDurationMode, overwrite)
	applyStringDefault(&setting.Language, defaultVolcengineLanguage, overwrite)
	setting.Region = defaultVolcengineRegion
	setting.Service = defaultVolcengineService
	setting.APIVersion = defaultVolcengineAPIVersion
	setting.SubmitAction = defaultVolcengineSubmitAction
	setting.QueryAction = defaultVolcengineQueryAction
	if setting.DurationSeconds <= 0 || overwrite {
		setting.DurationSeconds = 15
	}
	if setting.RequestTimeoutSeconds <= 0 || overwrite {
		setting.RequestTimeoutSeconds = defaultVolcengineRequestTimeout
	}
	if strings.TrimSpace(setting.APIKey) == "" {
		setting.APIKey = strings.TrimSpace(setting.AccessKey)
	}
	if strings.TrimSpace(setting.ModelName) == "" {
		setting.ModelName = strings.TrimSpace(setting.RequestKey)
	}
}

func envDefaultVolcengineAccessKey() string {
	return strings.TrimSpace(os.Getenv("VIDEO_BACKEND_VOLCENGINE_ACCESS_KEY"))
}

func envDefaultVolcengineSecretKey() string {
	return strings.TrimSpace(os.Getenv("VIDEO_BACKEND_VOLCENGINE_SECRET_KEY"))
}

func applyStringDefault(target *string, value string, overwrite bool) {
	if target == nil {
		return
	}
	if overwrite || strings.TrimSpace(*target) == "" {
		*target = value
	}
}

func applyStringDefaultIfValue(target *string, value string, overwrite bool) {
	if strings.TrimSpace(value) == "" {
		return
	}
	applyStringDefault(target, value, overwrite)
}

func shouldPromoteLegacySettingToVolcengine(setting *settingsdomain.VideoProviderSetting) bool {
	if setting == nil {
		return false
	}
	providerType := normalizeVideoProviderType(setting.ProviderType)
	if providerType != "" && providerType != videoProviderTypeGeneric {
		return false
	}
	if strings.TrimSpace(setting.AccessKey) != "" || strings.TrimSpace(setting.SecretKey) != "" {
		return false
	}
	apiURL := strings.ToLower(strings.TrimSpace(setting.APIURL))
	modelName := strings.ToLower(strings.TrimSpace(setting.ModelName))
	return strings.Contains(apiURL, "api.kegeai.top") || modelName == "omni-flash"
}

func normalizeVideoProviderType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case videoProviderTypeVolcengine, "volc", "volcengine_visual", "volc_visual":
		return videoProviderTypeVolcengine
	case "", videoProviderTypeGeneric, "custom", "legacy", "third_party", "third-party":
		return videoProviderTypeVolcengine
	default:
		return videoProviderTypeVolcengine
	}
}

func validateVideoProviderSetting(setting *settingsdomain.VideoProviderSetting) error {
	if setting == nil {
		return errors.New("video provider setting is required")
	}
	if strings.TrimSpace(setting.APIURL) == "" {
		return errors.New("api_url is required")
	}
	if strings.TrimSpace(setting.AccessKey) == "" {
		return errors.New("access_key is required")
	}
	if strings.TrimSpace(setting.SecretKey) == "" {
		return errors.New("secret_key is required")
	}
	if strings.TrimSpace(setting.RequestKey) == "" {
		return errors.New("request_key is required")
	}
	if strings.TrimSpace(setting.Region) == "" {
		return errors.New("region is required")
	}
	if strings.TrimSpace(setting.Service) == "" {
		return errors.New("service is required")
	}
	if strings.TrimSpace(setting.APIVersion) == "" {
		return errors.New("api_version is required")
	}
	if strings.TrimSpace(setting.SubmitAction) == "" {
		return errors.New("submit_action is required")
	}
	if strings.TrimSpace(setting.QueryAction) == "" {
		return errors.New("query_action is required")
	}
	if setting.DurationSeconds <= 0 {
		return errors.New("duration_seconds must be greater than 0")
	}
	if setting.RequestTimeoutSeconds <= 0 {
		return errors.New("request_timeout_seconds must be greater than 0")
	}
	return nil
}

func serializeVideoProviderSetting(setting *settingsdomain.VideoProviderSetting) gin.H {
	if setting == nil {
		return gin.H{}
	}

	return gin.H{
		"id":                      setting.ID,
		"config_key":              setting.ConfigKey,
		"provider_type":           setting.ProviderType,
		"api_url":                 setting.APIURL,
		"api_key":                 setting.APIKey,
		"access_key":              setting.AccessKey,
		"secret_key":              setting.SecretKey,
		"model_name":              setting.ModelName,
		"duration_seconds":        setting.DurationSeconds,
		"request_timeout_seconds": setting.RequestTimeoutSeconds,
		"task_status_url":         setting.TaskStatusURL,
		"public_base_url":         setting.PublicBaseURL,
		"region":                  setting.Region,
		"service":                 setting.Service,
		"request_key":             setting.RequestKey,
		"api_version":             setting.APIVersion,
		"submit_action":           setting.SubmitAction,
		"query_action":            setting.QueryAction,
		"ratio":                   setting.Ratio,
		"duration_mode":           setting.DurationMode,
		"language":                setting.Language,
		"enable_watermark":        setting.EnableWatermark,
		"created_at":              setting.CreatedAt,
		"updated_at":              setting.UpdatedAt,
	}
}
