package models

import (
	"strings"

	"gorm.io/gorm"
)

type ProviderFilter struct {
	ProviderType string
	IsActive     *bool
	Limit        int
}

type UsageLogFilter struct {
	ModelProviderID string
	ProjectID       string
	StageType       string
	Limit           int
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListProviders(filter ProviderFilter) ([]ModelProvider, error) {
	query := r.db.Model(&ModelProvider{})

	if filter.ProviderType != "" {
		query = query.Where("provider_type = ?", filter.ProviderType)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	var providers []ModelProvider
	err := query.Order("priority desc").Order("created_at desc").Limit(limit).Find(&providers).Error
	return providers, err
}

func (r *Repository) GetProvider(id string) (*ModelProvider, error) {
	var provider ModelProvider
	if err := r.db.First(&provider, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, err
	}
	return &provider, nil
}

func (r *Repository) CreateProvider(provider *ModelProvider) error {
	return r.db.Create(provider).Error
}

func (r *Repository) UpdateProvider(id string, updates map[string]interface{}) (*ModelProvider, error) {
	provider, err := r.GetProvider(id)
	if err != nil {
		return nil, err
	}
	if err := r.db.Model(provider).Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.GetProvider(id)
}

func (r *Repository) DeleteProvider(id string) error {
	return r.db.Delete(&ModelProvider{}, "id = ?", strings.TrimSpace(id)).Error
}

func (r *Repository) ListUsageLogs(filter UsageLogFilter) ([]ModelUsageLog, error) {
	query := r.db.Model(&ModelUsageLog{})

	if filter.ModelProviderID != "" {
		query = query.Where("model_provider_id = ?", filter.ModelProviderID)
	}
	if filter.ProjectID != "" {
		query = query.Where("project_id = ?", filter.ProjectID)
	}
	if filter.StageType != "" {
		query = query.Where("stage_type = ?", filter.StageType)
	}

	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}

	var logs []ModelUsageLog
	err := query.Order("created_at desc").Limit(limit).Find(&logs).Error
	return logs, err
}
