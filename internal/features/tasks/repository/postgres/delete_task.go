package tasks_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/Protonko/todo-go/internal/core/errors"
)

func (r *TasksRepositoryImpl) DeleteTask(
	ctx context.Context,
	id int,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	DELETE FROM todoapp.tasks
	WHERE id = $1;
	`

	cmdTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("exec error: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("task with id='%d' not found: %w", id, core_errors.ErrNotFound)
	}

	return nil
}
