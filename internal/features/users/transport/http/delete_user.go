package users_transport_http

import (
	"net/http"

	core_logger "github.com/Protonko/todo-go/internal/core/logger"
	core_http_response "github.com/Protonko/todo-go/internal/core/transport/http/response"
	core_http_utils "github.com/Protonko/todo-go/internal/core/transport/http/utils"
)

func (h *UsersHttpHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	log.Debug("Invoke DeleteUser handler")

	userId, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user id path value")
		return
	}

	if err := h.userService.DeleteUser(ctx, userId); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete user")
		return
	}

	responseHandler.NoContentResponse()
}
