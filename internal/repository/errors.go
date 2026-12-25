package repository

import (
	"errors"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

func HandleError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, redis.Nil):
		return ErrRecordNotFound
	case err != nil:
		return err
	default:
		return nil
	}
}

func Result[T any](result T, err error) (T, error) {
	if err != nil {
		var zero T
		return zero, HandleError(err)
	}

	return result, nil
}

func IsRecordNotFound(err error) bool {
	return errors.Is(err, ErrRecordNotFound)
}
