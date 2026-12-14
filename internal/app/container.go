package app

import (
	"log/slog"

	"github.com/dotuan0601/go-backend-template/internal/adapter/out/cache/redis"
	"github.com/dotuan0601/go-backend-template/internal/adapter/out/email"
	"github.com/dotuan0601/go-backend-template/internal/adapter/out/persistence/mysql"
	"github.com/dotuan0601/go-backend-template/internal/core/port"
	"github.com/dotuan0601/go-backend-template/internal/core/service"
)

// container is the dependency graph: driven adapters are injected into the
// core services, and only the inbound ports (use cases) are exposed to the
// driving adapters.
type container struct {
	userUseCase      port.UserUseCase
	emailJobUseCase  port.EmailJobUseCase
	statisticUseCase port.StatisticUseCase
}

func newContainer(infra *infrastructure, log *slog.Logger) *container {

	// Driven adapters (outbound)
	userRepository := mysql.NewUserRepository(infra.mysql.DB())
	jobRepository := mysql.NewJobRepository(infra.mysql.DB())
	userCache := redis.NewUserCache(infra.redis.Client(), log)
	emailSender := email.NewLogSender(log)

	// Core
	return &container{
		userUseCase:      service.NewUserService(userRepository, jobRepository, userCache),
		emailJobUseCase:  service.NewEmailJobService(jobRepository, emailSender),
		statisticUseCase: service.NewStatisticService(),
	}
}
