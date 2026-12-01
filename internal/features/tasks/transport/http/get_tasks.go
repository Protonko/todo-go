package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/Protonko/todo-go/internal/core/logger"
	core_http_request "github.com/Protonko/todo-go/internal/core/transport/http/request"
	core_http_response "github.com/Protonko/todo-go/internal/core/transport/http/response"
)

type GetTasksResponse []TaskDTOResponse

func (h *TasksHTTPHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	// TODO: USER ID
	taskID, limit, offset, err := getQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get 'limit'/'offset/'taskId' query param")
		return
	}

	taskDomains, err := h.tasksService.GetTasks(ctx, taskID, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get tasks")
		return
	}

	response := GetTasksResponse(taskDTOFromDomains(taskDomains))
	responseHandler.JSONResponse(response, http.StatusOK)

}

func getQueryParams(r *http.Request) (*int, *int, *int, error) {
	const (
		limitQueryParam, offsetQueryParam, taskIDQueryParam = "limit", "offset", "taskId"
	)

	taskID, err := core_http_request.GetIntQueryParam(r, taskIDQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'taskID' parameter: %w", err)
	}

	limit, err := core_http_request.GetIntQueryParam(r, limitQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'limit' parameter: %w", err)
	}

	offset, err := core_http_request.GetIntQueryParam(r, offsetQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'offset' parameter: %w", err)
	}

	return taskID, limit, offset, nil
}
