package app

import (
	"fmt"
	"log/slog"

	"github.com/dotuan0601/go-backend-template/internal/adapter/out/cache/redis"
	"github.com/dotuan0601/go-backend-template/internal/adapter/out/persistence/mysql"
	"github.com/dotuan0601/go-backend-template/internal/platform/config"
)

// infrastructure holds the external connections the driven adapters use.
type infrastructure struct {
	mysql *mysql.DataSource
	redis *redis.Client
}

func newInfrastructure(cfg *config.Config) (*infrastructure, error) {

	mysqlDS, err := mysql.New(cfg.MySQL)
	if err != nil {
		return nil, fmt.Errorf("init mysql: %w", err)
	}

	redisDS, err := redis.New(cfg.Redis.Host, cfg.Redis.Port)
	if err != nil {
		_ = mysqlDS.Close()
		return nil, fmt.Errorf("init redis: %w", err)
	}

	return &infrastructure{
		mysql: mysqlDS,
		redis: redisDS,
	}, nil
}

func (i *infrastructure) close(log *slog.Logger) {

	if err := i.redis.Close(); err != nil {
		log.Error("failed to close redis", "error", err)
	}

	if err := i.mysql.Close(); err != nil {
		log.Error("failed to close mysql", "error", err)
	}
}
