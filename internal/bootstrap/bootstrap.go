package bootstrap

import (
	"fmt"
	"videoBackend/internal/config"
	"videoBackend/internal/database"
	"videoBackend/internal/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Application struct {
	Config *config.Config
	Logger *zap.Logger
	DB     *gorm.DB
}

func New(basePath string) (*Application, error) {
	cfg, err := config.Load(basePath)
	if err != nil {
		return nil, err
	}

	zapLog, err := logger.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}

	db, err := database.NewMySQL(cfg.MySQL, zapLog)
	if err != nil {
		return nil, fmt.Errorf("init mysql: %w", err)
	}
	if err := database.EnsureRuntimeSchema(db); err != nil {
		return nil, fmt.Errorf("ensure runtime schema: %w", err)
	}

	return &Application{
		Config: cfg,
		Logger: zapLog,
		DB:     db,
	}, nil
}
