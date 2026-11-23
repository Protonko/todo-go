package users_transport_http

import (
	"net/http"

	core_logger "github.com/Protonko/todo-go/internal/core/logger"
	core_http_response "github.com/Protonko/todo-go/internal/core/transport/http/response"
	core_http_utils "github.com/Protonko/todo-go/internal/core/transport/http/utils"
)

type GetUserResponse UserDtoResponse

func (h *UsersHttpHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	userId, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user id path value")
		return
	}

	user, err := h.userService.GetUser(ctx, userId)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user")
		return
	}

	response := GetUserResponse(userDtoFromDomain(user))
	responseHandler.JSONResponse(response, http.StatusOK)
}
