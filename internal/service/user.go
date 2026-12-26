package service

import (
	"context"
	"log/slog"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/internal/tasks"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/crypto"
	"go-shop-backend/pkg/hasher"
	"go-shop-backend/pkg/mapper"
	"go-shop-backend/pkg/passkey"
	"go-shop-backend/pkg/token"
	"go-shop-backend/pkg/totp"

	"github.com/google/uuid"
)

type userService struct {
	userRepo                  repository.UserRepository
	tokenManager              token.Manager
	hasher                    hasher.Hasher
	totpManager               totp.Manager
	encryptionManager         crypto.EncryptionManager
	notificationTask          tasks.NotificationTask
	tokenRevocationRepo       repository.TokenRevocationRepository
	emailConfirmationCodeRepo repository.EmailConfirmationCodeRepository
	userEmailConfig           *UserEmailConfig
	passkeyManager            passkey.Manager
	passkeyRepo               repository.PasskeyRepository
	logger                    *slog.Logger
}

func NewUserService(
	userRepo repository.UserRepository,
	tokenManager token.Manager,
	hasher hasher.Hasher,
	totpManager totp.Manager,
	encryptionManager crypto.EncryptionManager,
	notificationTask tasks.NotificationTask,
	tokenRevocationRepo repository.TokenRevocationRepository,
	emailConfirmationCodeRepo repository.EmailConfirmationCodeRepository,
	userEmailConfig *UserEmailConfig,
	passkeyManager passkey.Manager,
	passkeyRepo repository.PasskeyRepository,
	logger *slog.Logger,
) *userService {
	if userEmailConfig == nil {
		panic("userService: userEmailConfig is nil")
	}

	return &userService{
		userRepo:                  userRepo,
		tokenManager:              tokenManager,
		hasher:                    hasher,
		totpManager:               totpManager,
		encryptionManager:         encryptionManager,
		notificationTask:          notificationTask,
		tokenRevocationRepo:       tokenRevocationRepo,
		emailConfirmationCodeRepo: emailConfirmationCodeRepo,
		userEmailConfig:           userEmailConfig,
		passkeyManager:            passkeyManager,
		passkeyRepo:               passkeyRepo,
		logger:                    logger,
	}
}

func (u *userService) Login(ctx context.Context, req dto.UserLoginRequest) (*dto.UserTokenResponse, error) {
	const op = "userService.Login"

	user, err := u.userRepo.GetByEmail(ctx, req.Email, repository.GetUserFilter{IncludeDeleted: true})
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperror.Wrap(op, apperror.ErrInvalidCredentials)
		}

		return nil, apperror.Wrap(op, err)
	}

	if err := u.verifyPasswordAnd2FA(ctx, user, req.Password, req.Code); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	if user.DeletedAt.Valid {
		return nil, apperror.Wrap(op, apperror.ErrUserProfileDeleted)
	}

	response, err := u.buildUserTokenResponse(user)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (u *userService) Register(ctx context.Context, req dto.UserRegisterRequest) (*dto.UserTokenResponse, error) {
	const op = "userService.Register"

	if err := u.checkEmail(ctx, req.Email); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	passwordHash, err := u.hasher.Hash(req.Password)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	user := &models.User{
		Email:        req.Email,
		PasswordHash: passwordHash,
		Role:         models.UserRoleCustomer,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	response, err := u.buildUserTokenResponse(user)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (u *userService) GetUserByID(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	const op = "userService.GetUserByID"

	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{IncludeDeleted: true})
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	if user.DeletedAt.Valid {
		return nil, apperror.Wrap(op, apperror.ErrUserProfileDeleted)
	}

	response, err := u.mapUser(user)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (u *userService) ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error {
	const op = "userService.ChangePassword"

	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{})
	if err != nil {
		return apperror.Wrap(op, err)
	}

	if err := u.verifyPasswordAnd2FA(ctx, user, req.Password, req.Code); err != nil {
		return apperror.Wrap(op, err)
	}

	passwordHash, err := u.hasher.Hash(req.NewPassword)
	if err != nil {
		return apperror.Wrap(op, err)
	}

	user.PasswordHash = passwordHash
	if err := u.userRepo.Update(ctx, user); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (u *userService) verifyPasswordAnd2FA(ctx context.Context, user *models.User, password, code string) error {
	if err := u.verifyPassword(password, user.PasswordHash); err != nil {
		return err
	}

	if user.TwoFAEnabled && user.TwoFASecret != nil {
		return u.verify2FACode(ctx, *user.TwoFASecret, code)
	}

	return nil
}

func (u *userService) verifyPassword(password, passwordHash string) error {
	const op = "userService.verifyPassword"

	match, err := u.hasher.Verify(password, passwordHash)
	if err != nil {
		return apperror.Wrap(op, err)
	}

	if !match {
		return apperror.Wrap(op, apperror.ErrInvalidCredentials)
	}

	return nil
}

func (u *userService) getUserByID(ctx context.Context, userID uuid.UUID, filter repository.GetUserFilter) (*models.User, error) {
	const op = "userService.getUserByID"

	user, err := u.userRepo.GetByID(ctx, userID, filter)
	switch {
	case repository.IsRecordNotFound(err):
		return nil, apperror.Wrap(op, apperror.ErrUserNotFound)
	case err != nil:
		return nil, apperror.Wrap(op, err)
	}

	return user, nil
}

func (u *userService) checkEmail(ctx context.Context, email string) error {
	const op = "userService.checkEmail"

	exists, err := u.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return apperror.Wrap(op, err)
	}

	if exists {
		return apperror.Wrap(op, apperror.ErrEmailTaken)
	}

	return nil
}

func (u *userService) mapUser(user *models.User) (*dto.UserResponse, error) {
	const op = "userService.mapUser"

	response, err := mapper.MapOne[*models.User, dto.UserResponse](user)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}
