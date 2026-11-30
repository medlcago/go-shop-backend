package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/logger"
	"go-shop-backend/pkg/mapper"
	"go-shop-backend/pkg/passkey"

	"github.com/google/uuid"
)

func (u *userService) BeginPasskeyRegistration(ctx context.Context, userID uuid.UUID) (*dto.BeginPasskeyRegistrationResponse, error) {
	const op = "userService.BeginPasskeyRegistration"

	user, err := u.loadPasskeyRegistrationUser(ctx, userID)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	credential, sessionID, err := u.passkeyManager.BeginRegistration(ctx, user)
	if err != nil {
		u.logger.ErrorContext(
			ctx,
			"failed to begin passkey registration",
			logger.Err(err),
			logger.Op(op),
		)

		return nil, apperror.Wrap(op, err)
	}

	return &dto.BeginPasskeyRegistrationResponse{
		CredentialCreation: credential,
		SessionID:          sessionID,
	}, nil
}

func (u *userService) FinishPasskeyRegistration(ctx context.Context, userID uuid.UUID, sessionID string, data []byte) error {
	const op = "userService.FinishPasskeyRegistration"

	user, err := u.loadPasskeyRegistrationUser(ctx, userID)
	if err != nil {
		return apperror.Wrap(op, err)
	}

	credential, err := u.passkeyManager.FinishRegistration(ctx, user, sessionID, data)
	if err != nil {
		u.logger.ErrorContext(
			ctx,
			"failed to finish passkey registration",
			logger.Err(err),
			logger.Op(op),
		)

		if errors.Is(err, passkey.ErrSessionNotFound) {
			return apperror.Wrap(op, apperror.ErrInvalidCredentials)
		}

		return apperror.Wrap(op, err)
	}

	passkeyCredential := &models.PasskeyCredential{
		UserID:       userID,
		CredentialID: credential.ID,
		Credential:   *credential,
		LastUsedAt:   new(time.Now().UTC()),
	}

	if err := u.passkeyRepo.Create(ctx, passkeyCredential); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (u *userService) BeginPasskeyLogin(ctx context.Context) (*dto.BeginPasskeyDiscoverableLoginResponse, error) {
	const op = "userService.BeginPasskeyLogin"

	credential, sessionID, err := u.passkeyManager.BeginDiscoverableLogin(ctx)
	if err != nil {
		u.logger.ErrorContext(
			ctx,
			"failed to begin passkey login",
			logger.Err(err),
			logger.Op(op),
		)

		return nil, apperror.Wrap(op, err)
	}

	return &dto.BeginPasskeyDiscoverableLoginResponse{
		CredentialAssertion: credential,
		SessionID:           sessionID,
	}, nil
}

func (u *userService) FinishPasskeyLogin(ctx context.Context, sessionID string, data []byte) (*dto.UserTokenResponse, error) {
	const op = "userService.FinishPasskeyLogin"

	validatedUser, validatedCredential, err := u.passkeyManager.FinishDiscoverableLogin(ctx, func(_ []byte, userHandle []byte) (passkey.User, error) {
		return u.loadPasskeyLoginUser(ctx, userHandle)
	}, sessionID, data)

	if err != nil {
		u.logger.ErrorContext(
			ctx,
			"failed to finish passkey login",
			logger.Err(err),
			logger.Op(op),
		)

		if errors.Is(err, passkey.ErrSessionNotFound) {
			return nil, apperror.Wrap(op, apperror.ErrInvalidCredentials)
		}

		return nil, apperror.Wrap(op, err)
	}

	user, ok := validatedUser.(*models.User)
	if !ok {
		return nil, apperror.Wrap(op, apperror.ErrInvalidCredentials)
	}

	passkeyCredential, err := u.passkeyRepo.GetByCredentialID(ctx, validatedCredential.ID)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	passkeyCredential.Credential = *validatedCredential
	passkeyCredential.LastUsedAt = new(time.Now().UTC())

	if err := u.passkeyRepo.Update(ctx, passkeyCredential); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	response, err := u.buildUserTokenResponse(user)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (u *userService) GetUserPasskeys(ctx context.Context, userID uuid.UUID) ([]*dto.PasskeyResponse, error) {
	const op = "userService.GetUserPasskeys"

	userPasskeys, err := u.passkeyRepo.GetListByUser(ctx, userID)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	response, err := u.mapUserPasskeys(userPasskeys)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (u *userService) UpdatePasskeyName(ctx context.Context, passkeyID uuid.UUID, userID uuid.UUID, req dto.UpdatePasskeyNameRequest) error {
	const op = "userService.UpdatePasskeyName"

	userPasskey, err := u.passkeyRepo.GetByUser(ctx, passkeyID, userID)
	switch {
	case repository.IsRecordNotFound(err):
		return apperror.Wrap(op, apperror.ErrForbidden)
	case err != nil:
		return apperror.Wrap(op, err)
	}

	userPasskey.Name = new(strings.ToUpper(strings.Join(strings.Fields(req.Name), " ")))
	if err := u.passkeyRepo.Update(ctx, userPasskey); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (u *userService) DeletePasskey(ctx context.Context, passkeyID uuid.UUID, userID uuid.UUID) error {
	const op = "userService.DeletePasskey"

	switch err := u.passkeyRepo.Delete(ctx, passkeyID, userID); {
	case repository.IsRecordNotFound(err):
		return apperror.Wrap(op, apperror.ErrForbidden)
	case err != nil:
		return apperror.Wrap(op, err)
	default:
		return nil
	}
}

func (u *userService) loadPasskeyRegistrationUser(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{})
	if err != nil {
		return nil, err
	}

	passkeys, err := u.passkeyRepo.GetListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.Passkeys = passkeys
	return user, nil
}

func (u *userService) loadPasskeyLoginUser(ctx context.Context, userHandle []byte) (passkey.User, error) {
	userID, err := uuid.FromBytes(userHandle)
	if err != nil {
		return nil, fmt.Errorf("failed to parse user handle: %w", err)
	}

	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{IncludeDeleted: true})
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	if user.DeletedAt.Valid {
		return nil, apperror.ErrUserProfileDeleted
	}

	userPasskeys, err := u.passkeyRepo.GetListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user passkeys: %w", err)
	}
	user.Passkeys = userPasskeys

	return user, nil
}

func (u *userService) mapUserPasskeys(userPasskeys []models.PasskeyCredential) ([]*dto.PasskeyResponse, error) {
	const op = "userService.mapUserPasskeys"

	response, err := mapper.MapList[models.PasskeyCredential, *dto.PasskeyResponse](userPasskeys)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}
