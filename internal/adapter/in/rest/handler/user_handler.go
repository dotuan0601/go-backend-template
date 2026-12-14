package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/dotuan0601/go-backend-template/internal/adapter/in/rest/response"
	"github.com/dotuan0601/go-backend-template/internal/core/port"
	"github.com/dotuan0601/go-backend-template/internal/platform/logger"
)

type UserHandler struct {
	userUseCase port.UserUseCase
	log         *slog.Logger
}

func NewUserHandler(
	userUseCase port.UserUseCase,
	log *slog.Logger,
) *UserHandler {

	return &UserHandler{
		userUseCase: userUseCase,
		log:         log,
	}
}

func (h *UserHandler) CreateUser(
	w http.ResponseWriter,
	r *http.Request,
) {

	h.log.Info("create user called")

	var req createUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error(r.Context(), h.log, "invalid create user request", err)
		response.Error(w, response.ErrBadRequest)
		return
	}

	user := req.toDomain()

	if err := h.userUseCase.CreateUser(r.Context(), user); err != nil {
		logger.Error(r.Context(), h.log, "create user failed", err)
		response.Error(w, toErrorCode(err))
		return
	}

	response.Success(w, newUserResponse(user))
}

func (h *UserHandler) GetUsers(
	w http.ResponseWriter,
	r *http.Request,
) {

	h.log.Info("get users called")

	users, err := h.userUseCase.GetUsers(r.Context())
	if err != nil {
		logger.Error(r.Context(), h.log, "get users failed", err)
		response.Error(w, toErrorCode(err))
		return
	}

	response.Success(w, newUserResponses(users))
}

func (h *UserHandler) GetUser(
	w http.ResponseWriter,
	r *http.Request,
) {

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		logger.Error(r.Context(), h.log, "invalid user id", err)
		response.Error(w, response.ErrBadRequest)
		return
	}

	user, err := h.userUseCase.GetUser(r.Context(), id)
	if err != nil {
		logger.Error(r.Context(), h.log, "get user failed", err)
		response.Error(w, toErrorCode(err))
		return
	}

	response.Success(w, newUserResponse(user))
}
