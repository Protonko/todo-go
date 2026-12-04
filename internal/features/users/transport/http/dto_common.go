package users_transport_http

import "github.com/Protonko/todo-go/internal/core/domain"

type UserDTOResponse struct {
	ID          int     `json:"id" example:"1"`
	Version     int     `json:"version" example:"1"`
	FullName    string  `json:"fullName" example:"John Doe"`
	PhoneNumber *string `json:"phoneNumber" example:"+79991112233"`
}

func userDTOFromDomain(user domain.User) UserDTOResponse {
	return UserDTOResponse{
		ID:          user.ID,
		Version:     user.Version,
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
