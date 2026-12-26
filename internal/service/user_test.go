package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	repoMocks "go-shop-backend/internal/repository/mocks"
	tasksMocks "go-shop-backend/internal/tasks/mocks"
	"go-shop-backend/pkg/apperror"
	cryptoMocks "go-shop-backend/pkg/crypto/mocks"
	hasherMocks "go-shop-backend/pkg/hasher/mocks"
	passkeyMocks "go-shop-backend/pkg/passkey/mocks"
	"go-shop-backend/pkg/testutils"
	"go-shop-backend/pkg/token"
	tokenMocks "go-shop-backend/pkg/token/mocks"
	totpMocks "go-shop-backend/pkg/totp/mocks"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

type UserServiceTestSuite struct {
	suite.Suite
	userRepo                  *repoMocks.MockUserRepository
	tokenManager              *tokenMocks.MockManager
	hasher                    *hasherMocks.MockHasher
	totpManager               *totpMocks.MockManager
	encryptionManager         *cryptoMocks.MockEncryptionManager
	notificationTask          *tasksMocks.MockNotificationTask
	tokenRevocationRepo       *repoMocks.MockTokenRevocationRepository
	emailConfirmationCodeRepo *repoMocks.MockEmailConfirmationCodeRepository
	userEmailConfig           *UserEmailConfig
	passkeyManager            *passkeyMocks.MockManager
	passkeyRepo               *repoMocks.MockPasskeyRepository
	userService               *userService

	ctx       context.Context
	userID    uuid.UUID
	passkeyID uuid.UUID
}

func (suite *UserServiceTestSuite) SetupTest() {
	suite.userRepo = repoMocks.NewMockUserRepository(suite.T())
	suite.tokenManager = tokenMocks.NewMockManager(suite.T())
	suite.hasher = hasherMocks.NewMockHasher(suite.T())
	suite.totpManager = totpMocks.NewMockManager(suite.T())
	suite.encryptionManager = cryptoMocks.NewMockEncryptionManager(suite.T())
	suite.notificationTask = tasksMocks.NewMockNotificationTask(suite.T())
	suite.tokenRevocationRepo = repoMocks.NewMockTokenRevocationRepository(suite.T())
	suite.emailConfirmationCodeRepo = repoMocks.NewMockEmailConfirmationCodeRepository(suite.T())
	suite.userEmailConfig = &UserEmailConfig{
		ConfirmationCodeLength: 6,
		ConfirmationCodeTTL:    2 * time.Minute,
	}
	suite.passkeyManager = passkeyMocks.NewMockManager(suite.T())
	suite.passkeyRepo = repoMocks.NewMockPasskeyRepository(suite.T())
	suite.userService = NewUserService(
		suite.userRepo,
		suite.tokenManager,
		suite.hasher,
		suite.totpManager,
		suite.encryptionManager,
		suite.notificationTask,
		suite.tokenRevocationRepo,
		suite.emailConfirmationCodeRepo,
		suite.userEmailConfig,
		suite.passkeyManager,
		suite.passkeyRepo,
		testutils.NewSlogLogger(),
	)

	suite.ctx = context.Background()
	suite.userID = uuid.New()
	suite.passkeyID = uuid.New()
}

func TestUserServiceTestSuite(t *testing.T) {
	suite.Run(t, new(UserServiceTestSuite))
}

// ==================== Login Tests ====================

func (suite *UserServiceTestSuite) TestLogin_Success() {
	req := dto.UserLoginRequest{
		Email:    "test@example.com",
		Password: "test123",
	}

	user := &models.User{
		ID:               uuid.New(),
		Email:            req.Email,
		PasswordHash:     "test123",
		Role:             models.UserRoleCustomer,
		TwoFAEnabled:     false,
		EmailConfirmedAt: new(time.Now()),
	}

	suite.userRepo.EXPECT().GetByEmail(suite.ctx, req.Email, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	payload := token.Payload{
		UserID:         user.ID.String(),
		UserRole:       string(user.Role),
		EmailConfirmed: user.EmailConfirmed(),
	}

	claims := &token.UserClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute))}

	suite.tokenManager.EXPECT().GenerateAccessToken(payload).
		Return("test_access_token", claims, nil).Once()

	suite.tokenManager.EXPECT().GenerateRefreshToken(payload).
		Return("test_refresh_token", claims, nil).Once()

	response, err := suite.userService.Login(suite.ctx, req)

	suite.NoError(err)
	suite.NotNil(response)
	suite.NotNil(response.User)
	suite.Equal(response.User.ID, user.ID)
	suite.Equal(response.User.Email, user.Email)
	suite.True(response.User.EmailConfirmed)
	suite.NotNil(response.TokenResponse)
	suite.Equal(response.AccessToken, "test_access_token")
	suite.Equal(response.RefreshToken, "test_refresh_token")
	suite.Equal("Bearer", response.TokenResponse.TokenType)
	suite.Equal(claims.ExpiresAt.Unix(), response.TokenResponse.AccessTokenExpiresAt)
	suite.Equal(claims.ExpiresAt.Unix(), response.TokenResponse.RefreshTokenExpiresAt)
}

func (suite *UserServiceTestSuite) TestLogin_UserNotFound() {
	req := dto.UserLoginRequest{
		Email:    "notfound@example.com",
		Password: "password123",
	}

	suite.userRepo.EXPECT().GetByEmail(suite.ctx, req.Email, repository.GetUserFilter{IncludeDeleted: true}).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.userService.Login(suite.ctx, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidCredentials)
	suite.ErrorContains(err, "userService.Login")
}

func (suite *UserServiceTestSuite) TestLogin_ProfileDeleted() {
	req := dto.UserLoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	user := &models.User{
		DeletedAt: gorm.DeletedAt(sql.NullTime{Time: time.Now(), Valid: true}),
	}

	suite.userRepo.EXPECT().GetByEmail(suite.ctx, req.Email, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().Verify(req.Password, mock.AnythingOfType("string")).
		Return(true, nil).Once()

	response, err := suite.userService.Login(suite.ctx, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserProfileDeleted)
	suite.ErrorContains(err, "userService.Login")
}

func (suite *UserServiceTestSuite) TestLogin_ProfileDeleted_2FAEnabled() {
	req := dto.UserLoginRequest{
		Email:    "test@example.com",
		Password: "password123",
		Code:     "123456",
	}

	user := &models.User{
		DeletedAt:        gorm.DeletedAt(sql.NullTime{Time: time.Now(), Valid: true}),
		TwoFAEnabled:     true,
		TwoFASecret:      new("secret"),
		TwoFAConfirmedAt: new(time.Now()),
	}

	suite.userRepo.EXPECT().GetByEmail(suite.ctx, req.Email, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().Verify(req.Password, mock.AnythingOfType("string")).
		Return(true, nil).Once()

	suite.encryptionManager.EXPECT().Decrypt(suite.ctx, *user.TwoFASecret).
		Return("decryptedKey", nil).Once()

	suite.totpManager.EXPECT().ValidateCode("decryptedKey", req.Code).
		Return(true).Once()

	response, err := suite.userService.Login(suite.ctx, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserProfileDeleted)
	suite.ErrorContains(err, "userService.Login")
}

func (suite *UserServiceTestSuite) TestLogin_InvalidPassword() {
	req := dto.UserLoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	user := &models.User{
		Email:        req.Email,
		PasswordHash: "test123",
	}

	suite.userRepo.EXPECT().GetByEmail(suite.ctx, req.Email, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().Verify(req.Password, user.PasswordHash).
		Return(false, nil).Once()

	response, err := suite.userService.Login(suite.ctx, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidCredentials)
	suite.ErrorContains(err, "userService.Login")
}

func (suite *UserServiceTestSuite) TestLogin_RepositoryError() {
	req := dto.UserLoginRequest{
		Email:    "test@test.test",
		Password: "test123",
	}

	repoErr := errors.New("database error")
	suite.userRepo.EXPECT().GetByEmail(suite.ctx, req.Email, repository.GetUserFilter{IncludeDeleted: true}).
		Return(nil, repoErr).Once()

	response, err := suite.userService.Login(suite.ctx, req)

	suite.Nil(response)
	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "userService.Login")
}

func (suite *UserServiceTestSuite) TestLogin_2FAEnabled_Success() {
	req := dto.UserLoginRequest{
		Email:    "test@example.com",
		Password: "test123",
		Code:     "123456",
	}

	user := &models.User{
		ID:               suite.userID,
		Email:            req.Email,
		PasswordHash:     "hashed_password",
		Role:             models.UserRoleCustomer,
		TwoFAEnabled:     true,
		TwoFASecret:      new("encrypted_secret"),
		TwoFAConfirmedAt: new(time.Now().UTC()),
	}

	suite.userRepo.EXPECT().GetByEmail(suite.ctx, req.Email, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	suite.encryptionManager.EXPECT().Decrypt(suite.ctx, *user.TwoFASecret).
		Return("decrypted_secret", nil).Once()

	suite.totpManager.EXPECT().ValidateCode("decrypted_secret", req.Code).
		Return(true).Once()

	payload := token.Payload{
		UserID:       user.ID.String(),
		UserRole:     string(user.Role),
		TwoFAEnabled: user.TwoFAEnabled,
	}

	claims := &token.UserClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute))}

	suite.tokenManager.EXPECT().GenerateAccessToken(payload).
		Return("test_access_token", claims, nil).Once()

	suite.tokenManager.EXPECT().GenerateRefreshToken(payload).
		Return("test_refresh_token", claims, nil).Once()

	response, err := suite.userService.Login(suite.ctx, req)

	suite.NoError(err)
	suite.NotNil(response)
	suite.NotNil(response.User)
	suite.Equal(response.User.ID, user.ID)
	suite.Equal(response.User.Email, user.Email)
	suite.NotNil(response.TokenResponse)
	suite.Equal(response.AccessToken, "test_access_token")
	suite.Equal(response.RefreshToken, "test_refresh_token")
	suite.Equal("Bearer", response.TokenResponse.TokenType)
	suite.Equal(claims.ExpiresAt.Unix(), response.TokenResponse.AccessTokenExpiresAt)
	suite.Equal(claims.ExpiresAt.Unix(), response.TokenResponse.RefreshTokenExpiresAt)
}

func (suite *UserServiceTestSuite) TestLogin_2FAEnabled_Invalid2FACode() {
	tests := []struct {
		name string
		req  dto.UserLoginRequest
		err  error
	}{
		{
			name: "empty 2fa code",
			req: dto.UserLoginRequest{
				Email:    "test@example.com",
				Password: "test123",
			},
			err: apperror.Err2FACodeRequired,
		},
		{
			name: "invalid 2fa code",
			req: dto.UserLoginRequest{
				Email:    "test@example.com",
				Password: "test123",
				Code:     "123456",
			},
			err: apperror.ErrInvalid2FACode,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			user := &models.User{
				ID:               suite.userID,
				Email:            tt.req.Email,
				PasswordHash:     "hashed_password",
				Role:             models.UserRoleCustomer,
				TwoFAEnabled:     true,
				TwoFASecret:      new("encrypted_secret"),
				TwoFAConfirmedAt: new(time.Now().UTC()),
			}

			suite.userRepo.EXPECT().GetByEmail(suite.ctx, tt.req.Email, repository.GetUserFilter{IncludeDeleted: true}).
				Return(user, nil).Once()

			suite.hasher.EXPECT().Verify(tt.req.Password, user.PasswordHash).
				Return(true, nil).Once()

			if tt.req.Code != "" {
				suite.encryptionManager.EXPECT().Decrypt(suite.ctx, *user.TwoFASecret).
					Return("decrypted_secret", nil).Once()

				suite.totpManager.EXPECT().ValidateCode("decrypted_secret", tt.req.Code).
					Return(false).Once()
			}

			response, err := suite.userService.Login(suite.ctx, tt.req)

			suite.Nil(response)
			suite.ErrorIs(err, tt.err)
			suite.ErrorContains(err, "userService.Login")
		})
	}
}

// ==================== Register Tests ====================

func (suite *UserServiceTestSuite) TestRegister_Success() {
	req := dto.UserRegisterRequest{
		Email:    "newuser@example.com",
		Password: "password123",
	}

	suite.userRepo.EXPECT().ExistsByEmail(suite.ctx, req.Email).
		Return(false, nil).Once()

	suite.hasher.EXPECT().Hash(req.Password).
		Return("test123", nil).Once()

	suite.userRepo.EXPECT().Create(suite.ctx, mock.MatchedBy(func(user *models.User) bool {
		user.ID = suite.userID
		return user.Email == req.Email && user.PasswordHash == "test123" && user.Role == models.UserRoleCustomer
	})).Return(nil).Once()

	payload := token.Payload{
		UserID:   suite.userID.String(),
		UserRole: string(models.UserRoleCustomer),
	}

	claims := &token.UserClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute))}

	suite.tokenManager.EXPECT().GenerateAccessToken(payload).
		Return("test_access_token", claims, nil).Once()

	suite.tokenManager.EXPECT().GenerateRefreshToken(payload).
		Return("test_refresh_token", claims, nil).Once()

	response, err := suite.userService.Register(suite.ctx, req)

	suite.NoError(err)
	suite.NotNil(response)
	suite.NotNil(response.User)
	suite.Equal(response.User.ID, suite.userID)
	suite.Equal(response.User.Email, req.Email)
	suite.NotNil(response.TokenResponse)
	suite.Equal(response.AccessToken, "test_access_token")
	suite.Equal(response.RefreshToken, "test_refresh_token")
	suite.Equal("Bearer", response.TokenResponse.TokenType)
	suite.Equal(claims.ExpiresAt.Unix(), response.TokenResponse.AccessTokenExpiresAt)
	suite.Equal(claims.ExpiresAt.Unix(), response.TokenResponse.RefreshTokenExpiresAt)
}

func (suite *UserServiceTestSuite) TestRegister_EmailAlreadyExists() {
	req := dto.UserRegisterRequest{
		Email:    "existing@example.com",
		Password: "password123",
	}

	suite.userRepo.EXPECT().ExistsByEmail(suite.ctx, req.Email).
		Return(true, nil).Once()

	response, err := suite.userService.Register(suite.ctx, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrEmailTaken)
	suite.ErrorContains(err, "userService.Register")
}

func (suite *UserServiceTestSuite) TestRegister_RepositoryError() {
	req := dto.UserRegisterRequest{
		Email:    "newuser@example.com",
		Password: "password123",
	}

	repoErr := errors.New("database error")
	suite.userRepo.EXPECT().ExistsByEmail(suite.ctx, req.Email).
		Return(false, repoErr).Once()

	response, err := suite.userService.Register(suite.ctx, req)

	suite.Nil(response)
	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "userService.Register")
}

// ==================== GetUserByID Tests ====================

func (suite *UserServiceTestSuite) TestGetUserByID_Success() {
	user := &models.User{
		ID:        suite.userID,
		Email:     "test@example.com",
		CreatedAt: time.Now(),
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	response, err := suite.userService.GetUserByID(suite.ctx, suite.userID)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(suite.userID, response.ID)
	suite.Equal(user.Email, response.Email)
	suite.NotZero(response.CreatedAt)
}

func (suite *UserServiceTestSuite) TestGetUserByID_NotFound() {
	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.userService.GetUserByID(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.GetUserByID")
}

func (suite *UserServiceTestSuite) TestGetUserByID_ProfileDeleted() {
	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(&models.User{ID: suite.userID, DeletedAt: gorm.DeletedAt(sql.NullTime{Time: time.Now(), Valid: true})}, nil).Once()

	response, err := suite.userService.GetUserByID(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserProfileDeleted)
	suite.ErrorContains(err, "userService.GetUserByID")
}

func (suite *UserServiceTestSuite) TestGetUserByID_RepositoryError() {
	repoErr := errors.New("database error")
	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(nil, repoErr).Once()

	response, err := suite.userService.GetUserByID(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "userService.GetUserByID")
}

// ==================== ChangePassword Tests ====================

func (suite *UserServiceTestSuite) TestChangePassword_Success() {
	req := dto.ChangePasswordRequest{
		Password:    "oldPassword123",
		NewPassword: "newPassword123",
	}

	user := &models.User{
		ID:           suite.userID,
		PasswordHash: "passwordHash",
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	suite.hasher.EXPECT().Hash(req.NewPassword).
		Return("newPasswordHash", nil).Once()

	suite.userRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(user *models.User) bool {
		return user.PasswordHash == "newPasswordHash"
	})).Return(nil).Once()

	err := suite.userService.ChangePassword(suite.ctx, suite.userID, req)
	suite.NoError(err)
}

func (suite *UserServiceTestSuite) TestChangePassword_UserNotFound() {
	req := dto.ChangePasswordRequest{
		Password:    "oldPassword123",
		NewPassword: "newPassword123",
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(nil, repository.ErrRecordNotFound).Once()

	err := suite.userService.ChangePassword(suite.ctx, suite.userID, req)

	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.ChangePassword")
}

func (suite *UserServiceTestSuite) TestChangePassword_InvalidCurrentPassword() {
	req := dto.ChangePasswordRequest{
		Password:    "oldPassword123",
		NewPassword: "newPassword123",
	}

	user := &models.User{
		ID:           suite.userID,
		PasswordHash: "passwordHash",
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().Verify(req.Password, user.PasswordHash).
		Return(false, nil).Once()

	err := suite.userService.ChangePassword(suite.ctx, suite.userID, req)

	suite.ErrorIs(err, apperror.ErrInvalidCredentials)
	suite.ErrorContains(err, "userService.ChangePassword")
}

func (suite *UserServiceTestSuite) TestChangePassword_2FAEnabled_Success() {
	req := dto.ChangePasswordRequest{
		Password:    "oldPassword123",
		NewPassword: "newPassword123",
		Code:        "123456",
	}

	user := &models.User{
		ID:           suite.userID,
		PasswordHash: "passwordHash",
		TwoFAEnabled: true,
		TwoFASecret:  new("secret"),
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	suite.encryptionManager.EXPECT().Decrypt(suite.ctx, *user.TwoFASecret).
		Return("decryptedSecret", nil).Once()

	suite.totpManager.EXPECT().ValidateCode("decryptedSecret", req.Code).
		Return(true).Once()

	suite.hasher.EXPECT().Hash(req.NewPassword).
		Return("newPasswordHash", nil).Once()

	suite.userRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(user *models.User) bool {
		return user.PasswordHash == "newPasswordHash"
	})).Return(nil).Once()

	err := suite.userService.ChangePassword(suite.ctx, suite.userID, req)
	suite.NoError(err)
}

func (suite *UserServiceTestSuite) TestChangePassword_2FAEnabled_InvalidCode() {
	req := dto.ChangePasswordRequest{
		Password:    "oldPassword123",
		NewPassword: "newPassword123",
		Code:        "123456",
	}

	user := &models.User{
		ID:           suite.userID,
		PasswordHash: "passwordHash",
		TwoFAEnabled: true,
		TwoFASecret:  new("secret"),
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.hasher.EXPECT().Verify(req.Password, user.PasswordHash).
		Return(true, nil).Once()

	suite.encryptionManager.EXPECT().Decrypt(suite.ctx, *user.TwoFASecret).
		Return("decryptedSecret", nil).Once()

	suite.totpManager.EXPECT().ValidateCode("decryptedSecret", req.Code).
		Return(false).Once()

	err := suite.userService.ChangePassword(suite.ctx, suite.userID, req)

	suite.ErrorIs(err, apperror.ErrInvalid2FACode)
	suite.ErrorContains(err, "userService.ChangePassword")
}
