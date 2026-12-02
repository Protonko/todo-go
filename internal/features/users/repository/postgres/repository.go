package users_postgres_repository

import (
	"context"

	"github.com/Protonko/todo-go/internal/core/domain"
	core_postgres_pool "github.com/Protonko/todo-go/internal/core/repository/postgres/pool"
)

type UsersRepository interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error)
	GetUser(ctx context.Context, id int) (domain.User, error)
	DeleteUser(ctx context.Context, id int) error
	PatchUser(ctx context.Context, id int, patch domain.User) (domain.User, error)
}
type UsersRepositoryImpl struct {
	pool core_postgres_pool.Pool
}

func NewUsersRepository(pool core_postgres_pool.Pool) *UsersRepositoryImpl {
	return &UsersRepositoryImpl{
		pool: pool,
	}
}
