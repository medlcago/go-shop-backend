package service

import (
	"context"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/apperror"

	"github.com/google/uuid"
)

func (u *userService) Setup2FA(ctx context.Context, userID uuid.UUID) (*dto.Setup2FAResponse, error) {
	const op = "userService.Setup2FA"

	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{})
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	if user.TwoFAEnabled {
		return nil, apperror.Wrap(op, apperror.Err2FAAlreadyEnabled)
	}

	key, err := u.totpManager.GenerateSecret(user.Email)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	encryptedKey, err := u.encryptionManager.Encrypt(ctx, key.Secret)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	user.TwoFASecret = &encryptedKey

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return &dto.Setup2FAResponse{
		Secret: key.Secret,
		QRCode: key.QRCode,
	}, nil
}

func (u *userService) Confirm2FA(ctx context.Context, userID uuid.UUID, req dto.Confirm2FARequest) error {
	const op = "userService.Confirm2FA"

	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{})
	if err != nil {
		return apperror.Wrap(op, err)
	}

	if err := u.verifyPassword(req.Password, user.PasswordHash); err != nil {
		return apperror.Wrap(op, err)
	}

	if user.TwoFASecret == nil {
		return apperror.Wrap(op, apperror.Err2FANotInitialized)
	}

	if user.TwoFAEnabled {
		return apperror.Wrap(op, apperror.Err2FAAlreadyEnabled)
	}

	if err := u.verify2FACode(ctx, *user.TwoFASecret, req.Code); err != nil {
		return apperror.Wrap(op, err)
	}

	user.TwoFAEnabled = true
	user.TwoFAConfirmedAt = new(time.Now().UTC())

	if err := u.userRepo.Update(ctx, user); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (u *userService) Disable2FA(ctx context.Context, userID uuid.UUID, req dto.Disable2FARequest) error {
	const op = "userService.Disable2FA"

	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{})
	if err != nil {
		return apperror.Wrap(op, err)
	}

	if err := u.verifyPassword(req.Password, user.PasswordHash); err != nil {
		return apperror.Wrap(op, err)
	}

	if !user.TwoFAEnabled || user.TwoFASecret == nil {
		return apperror.Wrap(op, apperror.Err2FANotEnabled)
	}

	if err := u.verify2FACode(ctx, *user.TwoFASecret, req.Code); err != nil {
		return apperror.Wrap(op, err)
	}

	user.TwoFAEnabled = false
	user.TwoFASecret = nil
	user.TwoFAConfirmedAt = nil

	if err := u.userRepo.Update(ctx, user); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (u *userService) verify2FACode(ctx context.Context, secret string, code string) error {
	const op = "userService.verify2FACode"

	if code == "" {
		return apperror.Wrap(op, apperror.Err2FACodeRequired)
	}

	decryptedKey, err := u.encryptionManager.Decrypt(ctx, secret)
	if err != nil {
		return apperror.Wrap(op, err)
	}

	if !u.totpManager.ValidateCode(decryptedKey, code) {
		return apperror.Wrap(op, apperror.ErrInvalid2FACode)
	}

	return nil
}
