package apperror

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
)

func Wrap(op string, err error) error {
	if err == nil {
		return nil
	}

	wrapped := fmt.Errorf("%s: %w", op, err)

	if appErr, ok := errors.AsType[*AppError](err); ok {
		return &AppError{
			Code:    appErr.Code,
			Message: appErr.Message,
			Err:     wrapped,
			Details: maps.Clone(appErr.Details),
		}
	}

	return &AppError{
		Code:    http.StatusInternalServerError,
		Message: http.StatusText(http.StatusInternalServerError),
		Err:     wrapped,
	}
}
