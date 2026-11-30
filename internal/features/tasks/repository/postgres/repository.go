package tasks_postgres_repository

import (
	"context"

	"github.com/Protonko/todo-go/internal/core/domain"
	core_postgres_pool "github.com/Protonko/todo-go/internal/core/repository/postgres/pool"
)

type TasksRepository interface {
	CreateTask(ctx context.Context, task domain.Task) (domain.Task, error)
	GetTasks(ctx context.Context, id *int, offset *int, limit *int) ([]domain.Task, error)
	GetTask(ctx context.Context, id int) (domain.Task, error)
	DeleteTask(ctx context.Context, id int) error
	PatchTask(ctx context.Context, id int, task domain.Task) (domain.Task, error)
}

type TasksRepositoryImpl struct {
	pool core_postgres_pool.Pool
}

func NewTasksRepository(pool core_postgres_pool.Pool) *TasksRepositoryImpl {
	return &TasksRepositoryImpl{
		pool: pool,
	}
}
