package users_service

import (
	"context"

	"github.com/Protonko/todo-go/internal/core/domain"
	users_postgres_repository "github.com/Protonko/todo-go/internal/features/users/repository/postgres"
)

type UsersService interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error)
	GetUser(ctx context.Context, id int) (domain.User, error)
	DeleteUser(ctx context.Context, id int) error
	PatchUser(ctx context.Context, id int, patch domain.UserPatch) (domain.User, error)
}

type UsersServiceImpl struct {
	usersRepository users_postgres_repository.UsersRepository
}

func NewUsersService(usersRepository users_postgres_repository.UsersRepository) *UsersServiceImpl {
	return &UsersServiceImpl{
		usersRepository: usersRepository,
	}
}
