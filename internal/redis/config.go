package redis

import (
	"fmt"
	"videoBackend/internal/config"
)

func DBURL(cfg *config.Config, db int) string {
	if cfg.Redis.Password != "" {
		return fmt.Sprintf("redis://:%s@%s:%d/%d", cfg.Redis.Password, cfg.Redis.Host, cfg.Redis.Port, db)
	}
	return fmt.Sprintf("redis://%s:%d/%d", cfg.Redis.Host, cfg.Redis.Port, db)
}

func QueueURL(cfg *config.Config) string {
	return DBURL(cfg, cfg.Redis.QueueDB)
}

func ResultURL(cfg *config.Config) string {
	return DBURL(cfg, cfg.Redis.ResultDB)
}

func PubSubURL(cfg *config.Config) string {
	return DBURL(cfg, cfg.Redis.PubSubDB)
}

func CacheURL(cfg *config.Config) string {
	return DBURL(cfg, cfg.Redis.CacheDB)
}
