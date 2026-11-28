package tasks_service

import (
	"context"
	"fmt"

	"github.com/Protonko/todo-go/internal/core/domain"
)

func (s *TasksServiceImpl) GetTask(
	ctx context.Context,
	id int,
) (domain.Task, error) {
	task, err := s.tasksRepository.GetTask(ctx, id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}
