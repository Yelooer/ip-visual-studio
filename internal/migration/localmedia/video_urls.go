package localmedia

import (
	"encoding/json"
	"fmt"
	"strings"
	"videoBackend/internal/config"
	"videoBackend/internal/domain/projects"
	"videoBackend/internal/storage"

	"gorm.io/gorm"
)

type VideoURLRepairReport struct {
	StagesScanned int
	StagesUpdated int
	VideosUpdated int
}

func RepairVideoStageURLs(db *gorm.DB, cfg *config.Config) (VideoURLRepairReport, error) {
	var report VideoURLRepairReport
	if db == nil {
		return report, fmt.Errorf("mysql db is nil")
	}
	if cfg == nil {
		return report, fmt.Errorf("config is nil")
	}

	var stages []projects.ProjectStage
	if err := db.Select("id", "stage_type", "output_data").
		Where("stage_type = ?", "video_generation").
		Find(&stages).Error; err != nil {
		return report, err
	}

	report.StagesScanned = len(stages)
	for _, stage := range stages {
		if len(strings.TrimSpace(string(stage.OutputData))) == 0 {
			continue
		}

		var payload interface{}
		if err := json.Unmarshal(stage.OutputData, &payload); err != nil {
			return report, fmt.Errorf("parse project_stages.output_data %s: %w", stage.ID, err)
		}

		changedVideos := storage.NormalizeVideoStagePayloadInPlace(cfg, stage.StageType, payload)
		if changedVideos == 0 {
			continue
		}

		normalized, err := json.Marshal(payload)
		if err != nil {
			return report, fmt.Errorf("marshal project_stages.output_data %s: %w", stage.ID, err)
		}

		if err := db.Model(&projects.ProjectStage{}).
			Where("id = ?", stage.ID).
			Update("output_data", string(normalized)).Error; err != nil {
			return report, fmt.Errorf("update project_stages.output_data %s: %w", stage.ID, err)
		}

		report.StagesUpdated++
		report.VideosUpdated += changedVideos
	}

	return report, nil
}
