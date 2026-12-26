package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type tokenRevocationRepository struct {
	client redis.UniversalClient
	prefix string
}

func NewTokenRevocationRepository(
	client redis.UniversalClient,
	prefix string,
) *tokenRevocationRepository {
	return &tokenRevocationRepository{
		client: client,
		prefix: prefix,
	}
}

func (r *tokenRevocationRepository) key(tokenType string, tokenID string) string {
	return fmt.Sprintf("%s_blacklist:%s_%s", r.prefix, tokenType, tokenID)
}

func (r *tokenRevocationRepository) Revoke(
	ctx context.Context,
	tokenID string,
	tokenType string,
	expiresAt time.Time,
) (bool, error) {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return false, nil
	}

	return r.client.SetNX(ctx, r.key(tokenType, tokenID), "1", ttl).Result()
}
