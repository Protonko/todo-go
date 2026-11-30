package tasks_transport_http

import (
	"net/http"

	core_http_server "github.com/Protonko/todo-go/internal/core/transport/http/server"
	tasks_service "github.com/Protonko/todo-go/internal/features/tasks/service"
)

type TasksHTTPHandler struct {
	tasksService tasks_service.TasksService
}

func NewTasksHTTPHandler(tasksService tasks_service.TasksService) *TasksHTTPHandler {
	return &TasksHTTPHandler{
		tasksService: tasksService,
	}
}

func (h *TasksHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/tasks",
			Handler: h.CreateTask,
		},
		{
			Method:  http.MethodGet,
			Path:    "/tasks",
			Handler: h.GetTasks,
		},
		{
			Method:  http.MethodGet,
			Path:    "/tasks/{id}",
			Handler: h.GetTask,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/tasks/{id}",
			Handler: h.DeleteTask,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/tasks/{id}",
			Handler: h.PatchTask,
		},
	}
}
