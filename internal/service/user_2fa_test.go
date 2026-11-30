package service

import (
	"errors"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/totp"

	"github.com/stretchr/testify/mock"
)

// ==================== Setup2FA Tests ====================

func (suite *UserServiceTestSuite) TestSetup2FA_Success() {
	user := &models.User{
		ID:    suite.userID,
		Email: "test@example.com",
	}

	secret := "secret123"
	encrypted := "encrypted_secret"

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.totpManager.EXPECT().
		GenerateSecret(user.Email).
		Return(&totp.Secret{Secret: secret, QRCode: "qr"}, nil).Once()

	suite.encryptionManager.EXPECT().
		Encrypt(suite.ctx, secret).
		Return(encrypted, nil).Once()

	suite.userRepo.EXPECT().
		Update(suite.ctx, mock.MatchedBy(func(user *models.User) bool {
			return user.TwoFASecret != nil && *user.TwoFASecret == encrypted
		})).
		Return(nil).Once()

	response, err := suite.userService.Setup2FA(suite.ctx, suite.userID)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(secret, response.Secret)
	suite.Equal("qr", response.QRCode)
}

func (suite *UserServiceTestSuite) TestSetup2FA_2FAAlreadyEnabled() {
	user := &models.User{
		ID:               suite.userID,
		TwoFAEnabled:     true,
		TwoFASecret:      new("secret"),
		TwoFAConfirmedAt: new(time.Now().UTC()),
	}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	response, err := suite.userService.Setup2FA(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.Err2FAAlreadyEnabled)
	suite.ErrorContains(err, "userService.Setup2FA")
}

func (suite *UserServiceTestSuite) TestSetup2FA_EncryptionError() {
	user := &models.User{
		ID:    suite.userID,
		Email: "test@test.com",
	}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.totpManager.EXPECT().
		GenerateSecret(user.Email).
		Return(&totp.Secret{Secret: "secret", QRCode: "qr"}, nil).Once()

	encryptionErr := errors.New("encryption error")
	suite.encryptionManager.EXPECT().
		Encrypt(suite.ctx, "secret").
		Return("", encryptionErr).Once()

	response, err := suite.userService.Setup2FA(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, encryptionErr)
	suite.ErrorContains(err, "userService.Setup2FA")
}

func (suite *UserServiceTestSuite) TestSetup2FA_UserNotFound() {
	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.userService.Setup2FA(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.Setup2FA")
}

// ==================== Confirm2FA Tests ====================

func (suite *UserServiceTestSuite) TestConfirm2FA_Success() {
	secret := "encrypted"
	decrypted := "decrypted"

	user := &models.User{
		ID:           suite.userID,
		PasswordHash: "password_hash",
		TwoFASecret:  new(secret),
	}

	req := dto.Confirm2FARequest{
		Password: "password123",
		Code:     "123456",
	}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().
		Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	suite.encryptionManager.EXPECT().
		Decrypt(suite.ctx, secret).
		Return(decrypted, nil).Once()

	suite.totpManager.EXPECT().
		ValidateCode(decrypted, req.Code).
		Return(true).Once()

	suite.userRepo.EXPECT().
		Update(suite.ctx, mock.MatchedBy(func(user *models.User) bool {
			return user.TwoFAEnabled && user.TwoFAConfirmedAt != nil
		})).
		Return(nil).Once()

	err := suite.userService.Confirm2FA(suite.ctx, suite.userID, req)

	suite.NoError(err)
	suite.True(user.TwoFAEnabled)
	suite.NotNil(user.TwoFAConfirmedAt)
}

func (suite *UserServiceTestSuite) TestConfirm2FA_2FANotInitialized() {
	user := &models.User{
		PasswordHash: "password_hash",
	}

	req := dto.Confirm2FARequest{Password: "123123"}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().
		Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	err := suite.userService.Confirm2FA(suite.ctx, suite.userID, req)
	suite.ErrorIs(err, apperror.Err2FANotInitialized)
	suite.ErrorContains(err, "userService.Confirm2FA")
}

func (suite *UserServiceTestSuite) TestConfirm2FA_2FAAlreadyEnabled() {
	user := &models.User{
		PasswordHash:     "password_hash",
		TwoFASecret:      new("secret"),
		TwoFAEnabled:     true,
		TwoFAConfirmedAt: new(time.Now().UTC()),
	}

	req := dto.Confirm2FARequest{Password: "123123"}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().
		Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	err := suite.userService.Confirm2FA(suite.ctx, suite.userID, req)
	suite.ErrorIs(err, apperror.Err2FAAlreadyEnabled)
	suite.ErrorContains(err, "userService.Confirm2FA")
}

func (suite *UserServiceTestSuite) TestConfirm2FA_InvalidPassword() {
	user := &models.User{
		PasswordHash: "password_hash",
	}

	req := dto.Confirm2FARequest{Password: "wrong"}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().
		Verify(req.Password, user.PasswordHash).
		Return(false, nil).Once()

	err := suite.userService.Confirm2FA(suite.ctx, suite.userID, req)
	suite.ErrorIs(err, apperror.ErrInvalidCredentials)
	suite.ErrorContains(err, "userService.Confirm2FA")
}

func (suite *UserServiceTestSuite) TestConfirm2FA_InvalidCode() {
	secret := "enc"

	user := &models.User{
		PasswordHash: "password_hash",
		TwoFASecret:  new(secret),
	}

	req := dto.Confirm2FARequest{
		Password: "pass",
		Code:     "000000",
	}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().
		Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	suite.encryptionManager.EXPECT().
		Decrypt(suite.ctx, secret).
		Return("real", nil).Once()

	suite.totpManager.EXPECT().
		ValidateCode("real", req.Code).
		Return(false).Once()

	err := suite.userService.Confirm2FA(suite.ctx, suite.userID, req)
	suite.ErrorIs(err, apperror.ErrInvalid2FACode)
	suite.ErrorContains(err, "userService.Confirm2FA")
}

func (suite *UserServiceTestSuite) TestConfirm2FA_UserNotFound() {
	req := dto.Confirm2FARequest{
		Password: "pass",
		Code:     "000000",
	}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(nil, repository.ErrRecordNotFound).Once()

	err := suite.userService.Confirm2FA(suite.ctx, suite.userID, req)
	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.Confirm2FA")
}

// ==================== Disable2FA Tests ====================

func (suite *UserServiceTestSuite) TestDisable2FA_Success() {
	secret := "enc"

	user := &models.User{
		PasswordHash: "password_hash",
		TwoFAEnabled: true,
		TwoFASecret:  new(secret),
	}

	req := dto.Disable2FARequest{
		Password: "password123",
		Code:     "123456",
	}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().
		Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	suite.encryptionManager.EXPECT().
		Decrypt(suite.ctx, secret).
		Return("real", nil).Once()

	suite.totpManager.EXPECT().
		ValidateCode("real", req.Code).
		Return(true).Once()

	suite.userRepo.EXPECT().
		Update(suite.ctx, mock.MatchedBy(func(user *models.User) bool {
			return !user.TwoFAEnabled && user.TwoFASecret == nil && user.TwoFAConfirmedAt == nil
		})).
		Return(nil).Once()

	err := suite.userService.Disable2FA(suite.ctx, suite.userID, req)

	suite.NoError(err)
	suite.False(user.TwoFAEnabled)
	suite.Nil(user.TwoFASecret)
	suite.Nil(user.TwoFAConfirmedAt)
}

func (suite *UserServiceTestSuite) TestDisable2FA_2FANotEnabled() {
	user := &models.User{}

	req := dto.Disable2FARequest{Password: "123123"}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().
		Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	err := suite.userService.Disable2FA(suite.ctx, suite.userID, req)
	suite.ErrorIs(err, apperror.Err2FANotEnabled)
	suite.ErrorContains(err, "userService.Disable2FA")
}

func (suite *UserServiceTestSuite) TestDisable2FA_InvalidPassword() {
	user := &models.User{
		PasswordHash: "password_hash",
	}

	req := dto.Disable2FARequest{Password: "wrong"}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().
		Verify(req.Password, user.PasswordHash).
		Return(false, nil).Once()

	err := suite.userService.Disable2FA(suite.ctx, suite.userID, req)
	suite.ErrorIs(err, apperror.ErrInvalidCredentials)
	suite.ErrorContains(err, "userService.Disable2FA")
}

func (suite *UserServiceTestSuite) TestDisable2FA_InvalidCode() {
	secret := "secret"
	decrypted := "decrypted"

	user := &models.User{
		ID:               suite.userID,
		PasswordHash:     "password_hash",
		TwoFAEnabled:     true,
		TwoFASecret:      new(secret),
		TwoFAConfirmedAt: new(time.Now().UTC()),
	}

	req := dto.Disable2FARequest{
		Password: "password123",
		Code:     "123456",
	}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().
		Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	suite.encryptionManager.EXPECT().
		Decrypt(suite.ctx, secret).
		Return(decrypted, nil).Once()

	suite.totpManager.EXPECT().
		ValidateCode(decrypted, req.Code).
		Return(false).Once()

	err := suite.userService.Disable2FA(suite.ctx, suite.userID, req)
	suite.ErrorIs(err, apperror.ErrInvalid2FACode)
	suite.ErrorContains(err, "userService.Disable2FA")
}

func (suite *UserServiceTestSuite) TestDisable2FA_UserNotFound() {
	req := dto.Disable2FARequest{
		Password: "password123",
		Code:     "123456",
	}

	suite.userRepo.EXPECT().
		GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(nil, repository.ErrRecordNotFound).Once()

	err := suite.userService.Disable2FA(suite.ctx, suite.userID, req)
	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.Disable2FA")
}
