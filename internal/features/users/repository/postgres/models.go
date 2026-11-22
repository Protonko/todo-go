package users_postgres_repository

import "github.com/Protonko/todo-go/internal/core/domain"

type UserModel struct {
	ID          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func userDomainsFromModels(models []UserModel) []domain.User {
	var userDomains = make([]domain.User, len(models))

	for i, model := range models {
		userDomains[i] = domain.NewUser(
			model.ID,
			model.Version,
			model.FullName,
			model.PhoneNumber,
		)
	}

	return userDomains
}
