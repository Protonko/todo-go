package statistics_postgres_repository

import (
	"context"
	"time"

	"github.com/Protonko/todo-go/internal/core/domain"
	core_postgres_pool "github.com/Protonko/todo-go/internal/core/repository/postgres/pool"
)

type StatisticsRepository interface {
	GetTasks(ctx context.Context, userID *int, from *time.Time, to *time.Time) ([]domain.Task, error)
}

type StatisticsRepositoryImpl struct {
	pool core_postgres_pool.Pool
}

func NewStatisticsRepository(pool core_postgres_pool.Pool) *StatisticsRepositoryImpl {
	return &StatisticsRepositoryImpl{pool: pool}
}
