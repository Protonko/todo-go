package users_transport_http

import "github.com/Protonko/todo-go/internal/core/domain"

type UserDTOResponse struct {
	ID          int     `json:"id"`
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

func userDTOFromDomain(user domain.User) UserDTOResponse {
	return UserDTOResponse{
		ID:          user.ID,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}

func userDTOFromDomains(user []domain.User) []UserDTOResponse {
	userDTOs := make([]UserDTOResponse, len(user))

	for i, userDTO := range user {
		userDTOs[i] = userDTOFromDomain(userDTO)
	}

	return userDTOs
}
