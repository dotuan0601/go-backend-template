package port

import "github.com/dotuan0601/go-backend-template/internal/core/domain"

// StatisticUseCase is a driving port.
type StatisticUseCase interface {
	GetStatistic() domain.SystemStatistic
}
