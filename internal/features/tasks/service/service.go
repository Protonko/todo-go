package tasks_service

import (
	"context"

	"github.com/Protonko/todo-go/internal/core/domain"
	tasks_postgres_repository "github.com/Protonko/todo-go/internal/features/tasks/repository/postgres"
)

type TasksService interface {
	CreateTask(ctx context.Context, task domain.Task) (domain.Task, error)
	GetTasks(ctx context.Context, userID *int, limit *int, offset *int) ([]domain.Task, error)
	GetTask(ctx context.Context, id int) (domain.Task, error)
	DeleteTask(ctx context.Context, id int) error
	PatchTask(ctx context.Context, id int, patch domain.TaskPatch) (domain.Task, error)
}

type TasksServiceImpl struct {
	tasksRepository tasks_postgres_repository.TasksRepository
}

func NewTasksService(tasksRepository tasks_postgres_repository.TasksRepository) *TasksServiceImpl {
	return &TasksServiceImpl{
		tasksRepository: tasksRepository,
	}
}
