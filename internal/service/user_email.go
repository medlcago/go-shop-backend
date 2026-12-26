package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/repository"
	"go-shop-backend/internal/tasks"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/logger"
	"go-shop-backend/pkg/utils"

	"github.com/google/uuid"
)

type UserEmailConfig struct {
	ConfirmationCodeLength int
	ConfirmationCodeTTL    time.Duration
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

	code, err := utils.GenerateCode(u.userEmailConfig.ConfirmationCodeLength)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	ok, err := u.emailConfirmationCodeRepo.CreateIfAbsent(ctx, userID, code, u.userEmailConfig.ConfirmationCodeTTL)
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
		if errors.Is(err, tasks.ErrEmailConfirmationNotQueued) {
			u.deleteEmailConfirmationCode(ctx, op, userID, code)
		}
		return nil, apperror.Wrap(op, err)
	}

	return &dto.SendEmailConfirmationResponse{
		ExpiresIn: int(u.userEmailConfig.ConfirmationCodeTTL.Seconds()),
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
	confirmed, err := u.userRepo.MarkEmailConfirmed(ctx, userID, now)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}
	if !confirmed {
		return nil, apperror.Wrap(op, apperror.ErrEmailAlreadyConfirmed)
	}

	u.deleteEmailConfirmationCode(ctx, op, userID, req.Code)

	return &dto.ConfirmEmailResponse{
		OK:               true,
		EmailConfirmedAt: now.Format(time.RFC3339),
	}, nil
}

func (u *userService) verifyEmailCode(ctx context.Context, userID uuid.UUID, inputCode string) error {
	const op = "userService.verifyEmailCode"

	code, err := u.emailConfirmationCodeRepo.Get(ctx, userID)
	switch {
	case repository.IsRecordNotFound(err):
		return apperror.Wrap(op, apperror.ErrInvalidCode)
	case err != nil:
		return apperror.Wrap(op, err)
	}

	if subtle.ConstantTimeCompare([]byte(inputCode), []byte(code)) != 1 {
		return apperror.Wrap(op, apperror.ErrInvalidCode)
	}

	return nil
}

func (u *userService) deleteEmailConfirmationCode(ctx context.Context, op string, userID uuid.UUID, code string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()

	if err := u.emailConfirmationCodeRepo.DeleteIfMatches(cleanupCtx, userID, code); err != nil {
		u.logger.WarnContext(
			cleanupCtx,
			"failed to delete email confirmation code",
			slog.String("user_id", userID.String()),
			logger.Op(op),
			logger.Err(err),
		)
	}
}
