package database

import (
	"strings"
	settingsdomain "videoBackend/internal/domain/settings"

	"gorm.io/gorm"
)

func EnsureRuntimeSchema(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	return EnsureVideoProviderSettingsTable(db)
}

func EnsureVideoProviderSettingsTable(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	return db.AutoMigrate(&settingsdomain.VideoProviderSetting{})
}

func IsMissingTableError(err error) bool {
	if err == nil {
		return false
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "error 1146") ||
		(strings.Contains(message, "table") && strings.Contains(message, "doesn't exist"))
}
