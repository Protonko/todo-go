package statistics_transport_http

import (
	"net/http"

	core_http_server "github.com/Protonko/todo-go/internal/core/transport/http/server"
	statistics_service "github.com/Protonko/todo-go/internal/features/statistics/service"
)

type StatisticsHTTPHandler struct {
	statisticsService statistics_service.StatisticsService
}

func NewStatisticsHTTPHandler(
	statisticsService statistics_service.StatisticsService,
) *StatisticsHTTPHandler {
	return &StatisticsHTTPHandler{
		statisticsService: statisticsService,
	}
}

func (h *StatisticsHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/statistics",
			Handler: h.GetStatistics,
		},
	}
}
