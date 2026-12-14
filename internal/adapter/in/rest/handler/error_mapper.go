package handler

import (
	"errors"

	"github.com/dotuan0601/go-backend-template/internal/adapter/in/rest/response"
	"github.com/dotuan0601/go-backend-template/internal/core/domain"
)

// toErrorCode translates core errors into the HTTP adapter's error codes.
func toErrorCode(err error) response.ErrorCode {

	switch {
	case errors.Is(err, domain.ErrNotFound):
		return response.ErrNotFound
	case domain.IsValidationError(err):
		return response.ErrBadRequest
	default:
		return response.ErrSystem
	}
}
