package aiprofiles

import (
	"path/filepath"
	"videoBackend/internal/config"
)

func FilePath(cfg *config.Config) string {
	return filepath.Join(cfg.App.BasePath, cfg.AIProfiles.File)
}
