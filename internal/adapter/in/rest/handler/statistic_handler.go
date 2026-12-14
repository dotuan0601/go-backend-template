package handler

import (
	"net/http"

	"github.com/dotuan0601/go-backend-template/internal/adapter/in/rest/response"
	"github.com/dotuan0601/go-backend-template/internal/core/port"
)

type StatisticHandler struct {
	statisticUseCase port.StatisticUseCase
}

func NewStatisticHandler(
	statisticUseCase port.StatisticUseCase,
) *StatisticHandler {

	return &StatisticHandler{
		statisticUseCase: statisticUseCase,
	}
}

func (h *StatisticHandler) Statistic(
	w http.ResponseWriter,
	r *http.Request,
) {

	response.Success(
		w,
		newStatisticResponse(h.statisticUseCase.GetStatistic()),
	)
}
