package tasks_service

import (
	"context"
	"fmt"

	"github.com/Protonko/todo-go/internal/core/domain"
	core_errors "github.com/Protonko/todo-go/internal/core/errors"
)

func (s *TasksServiceImpl) GetTasks(
	ctx context.Context,
	userID *int,
	limit *int,
	offset *int,
) ([]domain.Task, error) {
	// TODO: Move to shared util (+update GetUsers service)
	if limit != nil && *limit < 0 {
		return nil, fmt.Errorf("limit must be greater than or equal to 0: %w", core_errors.ErrInvalidArgument)
	}

	if offset != nil && *offset < 0 {
		return nil, fmt.Errorf("limit must be greater than or equal to 0: %w", core_errors.ErrInvalidArgument)
	}

	tasks, err := s.tasksRepository.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}

	return tasks, nil
}
