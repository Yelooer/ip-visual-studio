package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"videoBackend/internal/bootstrap"
	modeldomain "videoBackend/internal/domain/models"
	"videoBackend/internal/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type modelProviderPayload struct {
	Name          string          `json:"name"`
	ProviderType  string          `json:"provider_type"`
	ExecutorClass string          `json:"executor_class"`
	APIURL        string          `json:"api_url"`
	APIKey        string          `json:"api_key"`
	ModelName     string          `json:"model_name"`
	MaxTokens     *int            `json:"max_tokens"`
	Temperature   *float64        `json:"temperature"`
	TopP          *float64        `json:"top_p"`
	Timeout       *int            `json:"timeout"`
	IsActive      *bool           `json:"is_active"`
	Priority      int             `json:"priority"`
	RateLimitRPM  *int            `json:"rate_limit_rpm"`
	RateLimitRPD  *int            `json:"rate_limit_rpd"`
	ExtraConfig   json.RawMessage `json:"extra_config"`
}

func ListModelProviders(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		repo := modeldomain.NewRepository(app.DB)

		var isActive *bool
		if raw := strings.TrimSpace(c.Query("is_active")); raw != "" {
			parsed := raw == "1" || strings.EqualFold(raw, "true")
			isActive = &parsed
		}

		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
		providers, err := repo.ListProviders(modeldomain.ProviderFilter{
			ProviderType: strings.TrimSpace(c.Query("provider_type")),
			IsActive:     isActive,
			Limit:        limit,
		})
		if err != nil {
			response.InternalError(c, err.Error(), nil)
			return
		}
		response.Success(c, gin.H{
			"items": providers,
			"count": len(providers),
		})
	}
}

func GetModelProvider(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		repo := modeldomain.NewRepository(app.DB)
		provider, err := repo.GetProvider(c.Param("id"))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.JSON(c, http.StatusNotFound, http.StatusNotFound, "provider not found", nil)
				return
			}
			response.InternalError(c, err.Error(), nil)
			return
		}
		response.Success(c, provider)
	}
}

func CreateModelProvider(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload modelProviderPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			response.BadRequest(c, err.Error(), nil)
			return
		}

		provider, err := buildModelProvider(payload)
		if err != nil {
			response.BadRequest(c, err.Error(), nil)
			return
		}

		repo := modeldomain.NewRepository(app.DB)
		if err := repo.CreateProvider(provider); err != nil {
			response.InternalError(c, err.Error(), nil)
			return
		}
		response.JSON(c, http.StatusCreated, http.StatusCreated, "created", provider)
	}
}

func UpdateModelProvider(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload modelProviderPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			response.BadRequest(c, err.Error(), nil)
			return
		}

		updates, err := buildModelProviderUpdates(payload)
		if err != nil {
			response.BadRequest(c, err.Error(), nil)
			return
		}

		repo := modeldomain.NewRepository(app.DB)
		provider, err := repo.UpdateProvider(c.Param("id"), updates)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.JSON(c, http.StatusNotFound, http.StatusNotFound, "provider not found", nil)
				return
			}
			response.InternalError(c, err.Error(), nil)
			return
		}
		response.Success(c, provider)
	}
}

func DeleteModelProvider(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		repo := modeldomain.NewRepository(app.DB)
		if err := repo.DeleteProvider(c.Param("id")); err != nil {
			response.InternalError(c, err.Error(), nil)
			return
		}
		response.Success(c, gin.H{"deleted": true})
	}
}

func ListModelUsageLogs(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		repo := modeldomain.NewRepository(app.DB)
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

		logs, err := repo.ListUsageLogs(modeldomain.UsageLogFilter{
			ModelProviderID: strings.TrimSpace(c.Query("model_provider_id")),
			ProjectID:       strings.TrimSpace(c.Query("project_id")),
			StageType:       strings.TrimSpace(c.Query("stage_type")),
			Limit:           limit,
		})
		if err != nil {
			response.InternalError(c, err.Error(), nil)
			return
		}
		response.Success(c, gin.H{
			"items": logs,
			"count": len(logs),
		})
	}
}

func buildModelProvider(payload modelProviderPayload) (*modeldomain.ModelProvider, error) {
	if strings.TrimSpace(payload.Name) == "" {
		return nil, errors.New("name is required")
	}
	if strings.TrimSpace(payload.ProviderType) == "" {
		return nil, errors.New("provider_type is required")
	}
	if strings.TrimSpace(payload.APIURL) == "" {
		return nil, errors.New("api_url is required")
	}
	if strings.TrimSpace(payload.ModelName) == "" {
		return nil, errors.New("model_name is required")
	}

	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	}

	extraConfig := payload.ExtraConfig
	if len(extraConfig) == 0 {
		extraConfig = json.RawMessage(`{}`)
	}

	return &modeldomain.ModelProvider{
		Name:          strings.TrimSpace(payload.Name),
		ProviderType:  strings.TrimSpace(payload.ProviderType),
		ExecutorClass: strings.TrimSpace(payload.ExecutorClass),
		APIURL:        strings.TrimSpace(payload.APIURL),
		APIKey:        payload.APIKey,
		ModelName:     strings.TrimSpace(payload.ModelName),
		MaxTokens:     valueOrDefaultInt(payload.MaxTokens, 2000),
		Temperature:   valueOrDefaultFloat(payload.Temperature, 0.7),
		TopP:          valueOrDefaultFloat(payload.TopP, 1.0),
		Timeout:       valueOrDefaultInt(payload.Timeout, 60),
		IsActive:      isActive,
		Priority:      payload.Priority,
		RateLimitRPM:  valueOrDefaultInt(payload.RateLimitRPM, 60),
		RateLimitRPD:  valueOrDefaultInt(payload.RateLimitRPD, 1000),
		ExtraConfig:   extraConfig,
	}, nil
}

func buildModelProviderUpdates(payload modelProviderPayload) (map[string]interface{}, error) {
	provider, err := buildModelProvider(payload)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"name":           provider.Name,
		"provider_type":  provider.ProviderType,
		"executor_class": provider.ExecutorClass,
		"api_url":        provider.APIURL,
		"api_key":        provider.APIKey,
		"model_name":     provider.ModelName,
		"max_tokens":     provider.MaxTokens,
		"temperature":    provider.Temperature,
		"top_p":          provider.TopP,
		"timeout":        provider.Timeout,
		"is_active":      provider.IsActive,
		"priority":       provider.Priority,
		"rate_limit_rpm": provider.RateLimitRPM,
		"rate_limit_rpd": provider.RateLimitRPD,
		"extra_config":   provider.ExtraConfig,
	}, nil
}

func valueOrDefaultInt(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

func valueOrDefaultFloat(value *float64, fallback float64) float64 {
	if value == nil {
		return fallback
	}
	return *value
}
