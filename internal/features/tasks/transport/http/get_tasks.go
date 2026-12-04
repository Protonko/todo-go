package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/Protonko/todo-go/internal/core/logger"
	core_http_request "github.com/Protonko/todo-go/internal/core/transport/http/request"
	core_http_response "github.com/Protonko/todo-go/internal/core/transport/http/response"
)

type GetTasksResponse []TaskDTOResponse

// GetTasks godoc
// @Summary Get tasks
// @Description Get tasks
// @Tags tasks
// @Produce json
// @Param userID query int false "User ID"
// @Param limit query int false "Page size"
// @Param offset query int false "Page offset"
// @Success 200 {object} GetTasksResponse "Tasks list"
// @Failure 400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure 500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router /tasks [get]
func (h *TasksHTTPHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	userID, limit, offset, err := getQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get 'limit'/'offset/'userID' query param")
		return
	}

	taskDomains, err := h.tasksService.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get tasks")
		return
	}

	response := GetTasksResponse(taskDTOFromDomains(taskDomains))
	responseHandler.JSONResponse(response, http.StatusOK)

}

func getQueryParams(r *http.Request) (*int, *int, *int, error) {
	const (
		limitQueryParam, offsetQueryParam, userIDQueryParam = "limit", "offset", "userID"
	)

	userID, err := core_http_request.GetIntQueryParam(r, userIDQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `userID` parameter: %w", err)
	}

	limit, err := core_http_request.GetIntQueryParam(r, limitQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `limit` parameter: %w", err)
	}

	offset, err := core_http_request.GetIntQueryParam(r, offsetQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `offset` parameter: %w", err)
	}

	return userID, limit, offset, nil
}
