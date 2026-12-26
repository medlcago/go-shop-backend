package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-shop-backend/internal/repository"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type emailConfirmationCodeRepository struct {
	client redis.UniversalClient
	prefix string
}

func NewEmailConfirmationCodeRepository(client redis.UniversalClient, prefix string) *emailConfirmationCodeRepository {
	return &emailConfirmationCodeRepository{
		client: client,
		prefix: prefix,
	}
}

func (r *emailConfirmationCodeRepository) key(userID uuid.UUID) string {
	return fmt.Sprintf("%s_email_confirmation:%s", r.prefix, userID)
}

func (r *emailConfirmationCodeRepository) CreateIfAbsent(
	ctx context.Context,
	userID uuid.UUID,
	code string,
	ttl time.Duration,
) (bool, error) {
	if ttl <= 0 {
		return false, errors.New("email confirmation code TTL must be positive")
	}

	return r.client.SetNX(
		ctx,
		r.key(userID),
		code,
		ttl,
	).Result()
}

func (r *emailConfirmationCodeRepository) Get(
	ctx context.Context,
	userID uuid.UUID,
) (string, error) {
	value, err := r.client.Get(
		ctx,
		r.key(userID),
	).Result()

	return repository.Result(value, err)

}

func (r *emailConfirmationCodeRepository) DeleteIfMatches(
	ctx context.Context,
	userID uuid.UUID,
	code string,
) error {
	return r.client.DelExArgs(ctx, r.key(userID), redis.DelExArgs{
		Mode:       "IFEQ",
		MatchValue: code,
	}).Err()
}
