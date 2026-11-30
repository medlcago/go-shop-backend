package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/repository"
	"go-shop-backend/internal/tasks"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/cache"
	"go-shop-backend/pkg/logger"
	"go-shop-backend/pkg/utils"

	"github.com/google/uuid"
)

const emailConfirmationCacheKeyPrefix = "email_confirmation"

type UserEmailConfig struct {
	EmailConfirmationCodeLength int
	EmailConfirmationCodeTTL    time.Duration
}

func (u *userService) SendEmailConfirmationCode(ctx context.Context, userID uuid.UUID) (*dto.SendEmailConfirmationResponse, error) {
	const op = "userService.SendEmailConfirmationCode"

	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{})
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	if user.EmailConfirmedAt != nil {
		return nil, apperror.Wrap(op, apperror.ErrEmailAlreadyConfirmed)
	}

	code, err := utils.GenerateCode(u.userEmailConfig.EmailConfirmationCodeLength)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	cacheKey := emailConfirmationCacheKey(userID)
	ok, err := u.cache.SetNX(ctx, cacheKey, code, u.userEmailConfig.EmailConfirmationCodeTTL)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}
	if !ok {
		return nil, apperror.Wrap(op, apperror.ErrEmailConfirmationCodeAlreadySent)
	}

	payload := tasks.SendEmailConfirmationCodePayload{
		Email: user.Email,
		Code:  code,
	}
	if err := u.notificationTask.SendEmailConfirmationCode(ctx, payload); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return &dto.SendEmailConfirmationResponse{
		ExpiresIn: int(u.userEmailConfig.EmailConfirmationCodeTTL.Seconds()),
	}, nil
}

func (u *userService) ConfirmEmail(ctx context.Context, userID uuid.UUID, req dto.ConfirmEmailRequest) (*dto.ConfirmEmailResponse, error) {
	const op = "userService.ConfirmEmail"

	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{})
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	if user.EmailConfirmedAt != nil {
		return nil, apperror.Wrap(op, apperror.ErrEmailAlreadyConfirmed)
	}

	if err := u.verifyEmailCode(ctx, userID, req.Code); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	now := time.Now().UTC()
	user.EmailConfirmedAt = &now
	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return &dto.ConfirmEmailResponse{
		OK:               true,
		EmailConfirmedAt: now.Format(time.RFC3339),
	}, nil
}

func (u *userService) verifyEmailCode(ctx context.Context, userID uuid.UUID, inputCode string) error {
	const op = "userService.verifyEmailCode"

	cacheKey := emailConfirmationCacheKey(userID)
	code, err := u.cache.Get(ctx, cacheKey)
	switch {
	case errors.Is(err, cache.ErrCacheMiss):
		return apperror.Wrap(op, apperror.ErrInvalidCode)
	case err != nil:
		return apperror.Wrap(op, err)
	}

	if subtle.ConstantTimeCompare([]byte(inputCode), []byte(code)) != 1 {
		return apperror.Wrap(op, apperror.ErrInvalidCode)
	}

	if err := u.cache.Delete(ctx, cacheKey); err != nil {
		u.logger.WarnContext(
			ctx,
			"failed to delete email confirmation code after success",
			slog.String("cache_key", cacheKey),
			logger.Op(op),
			logger.Err(err),
		)
	}

	return nil
}

func emailConfirmationCacheKey(userID uuid.UUID) string {
	return fmt.Sprintf("%s:%s", emailConfirmationCacheKeyPrefix, userID)
}
