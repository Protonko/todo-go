package statistics_service

import (
	"context"
	"time"

	"github.com/Protonko/todo-go/internal/core/domain"
	statistics_postgres_repository "github.com/Protonko/todo-go/internal/features/statistics/repository/postgres"
)

type StatisticsService interface {
	GetStatistics(ctx context.Context, userID *int, from *time.Time, to *time.Time) (domain.Statistics, error)
}

// TODO: Make private?
type StatisticsServiceImpl struct {
	statisticsRepository statistics_postgres_repository.StatisticsRepository
}

func NewStatisticsService(
	statisticsRepository statistics_postgres_repository.StatisticsRepository,
) *StatisticsServiceImpl {
	return &StatisticsServiceImpl{
		statisticsRepository: statisticsRepository,
	}
}
