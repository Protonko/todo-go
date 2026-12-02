package users_service

import (
	"context"
	"fmt"

	"github.com/Protonko/todo-go/internal/core/domain"
)

func (s *UsersServiceImpl) GetUser(
	ctx context.Context,
	id int,
) (domain.User, error) {
	user, err := s.usersRepository.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}
