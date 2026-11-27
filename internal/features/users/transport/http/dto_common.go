package users_transport_http

import "github.com/Protonko/todo-go/internal/core/domain"

// TODO Dto -> DTO
type UserDtoResponse struct {
	ID          int     `json:"id"`
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

func userDtoFromDomain(user domain.User) UserDtoResponse {
	return UserDtoResponse{
		ID:          user.ID,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}

func userDtoFromDomains(user []domain.User) []UserDtoResponse {
	userDTO := make([]UserDtoResponse, len(user))

	for i, userDto := range user {
		userDTO[i] = userDtoFromDomain(userDto)
	}

	return userDTO
}
