package logger

import (
	"os"
	"path/filepath"
	"strings"
	"time"
	"videoBackend/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

func New(cfg *config.Config) (*zap.Logger, error) {
	if cfg.App.Debug {
		return zap.NewDevelopment()
	}

	logPath := strings.TrimPrefix(cfg.Logs.FileName, "/")
	fullPath := filepath.Join(cfg.App.BasePath, logPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return nil, err
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		switch cfg.Logs.TimePrecision {
		case "second":
			enc.AppendString(t.Format("2006-01-02 15:04:05"))
		default:
			enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
		}
	}
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.TimeKey = "created_at"

	var encoder zapcore.Encoder
	switch cfg.Logs.TextFormat {
	case "console":
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	default:
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	writer := zapcore.AddSync(&lumberjack.Logger{
		Filename:   fullPath,
		MaxSize:    cfg.Logs.MaxSizeMB,
		MaxBackups: cfg.Logs.MaxBackups,
		MaxAge:     cfg.Logs.MaxAgeDays,
		Compress:   cfg.Logs.Compress,
	})

	core := zapcore.NewCore(encoder, writer, zap.InfoLevel)
	return zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.WarnLevel)), nil
}
