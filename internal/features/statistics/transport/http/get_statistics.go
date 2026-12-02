package statistics_transport_http

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Protonko/todo-go/internal/core/domain"
	core_logger "github.com/Protonko/todo-go/internal/core/logger"
	core_http_request "github.com/Protonko/todo-go/internal/core/transport/http/request"
	core_http_response "github.com/Protonko/todo-go/internal/core/transport/http/response"
)

type GetStatisticsResponse struct {
	TasksCreated              int      `json:"tasksCreated"`
	TasksCompleted            int      `json:"tasksCompleted"`
	TasksCompletedRate        *float64 `json:"tasksCompletedRate"`
	TaskAverageCompletionTime *string  `json:"taskAverageCompletionTime"`
}

func (h *StatisticsHTTPHandler) GetStatistics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, w)
	userID, from, to, err := getQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get userID/from/to query params")
		return
	}

	statistics, err := h.statisticsService.GetStatistics(ctx, userID, from, to)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get statistics")
		return
	}

	response := toDTOFromDomain(statistics)
	responseHandler.JSONResponse(response, http.StatusOK)

}

func getQueryParams(r *http.Request) (*int, *time.Time, *time.Time, error) {
	const (
		userIDQueryParam, fromQueryParam, toQueryParam = "userID", "from", "to"
	)

	userID, err := core_http_request.GetIntQueryParam(r, userIDQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `userID`: %w", err)
	}

	from, err := core_http_request.GetDateQueryParam(r, fromQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `from`: %w", err)
	}

	to, err := core_http_request.GetDateQueryParam(r, toQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `to`: %w", err)
	}

	return userID, from, to, nil
}

func toDTOFromDomain(statistics domain.Statistics) GetStatisticsResponse {
	var avgTime *string
	if statistics.TaskAverageCompletionTime != nil {
		duration := statistics.TaskAverageCompletionTime.String()
		avgTime = &duration
	}
	return GetStatisticsResponse{
		TasksCreated:              statistics.TasksCreated,
		TasksCompleted:            statistics.TasksCompleted,
		TasksCompletedRate:        statistics.TasksCompletedRate,
		TaskAverageCompletionTime: avgTime,
	}
}
