package service

import (
	"time"

	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/token"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== RefreshToken Tests ====================

func (suite *UserServiceTestSuite) TestRefreshToken_Success() {
	tokenString := "refresh-token"

	user := &models.User{
		ID:        suite.userID,
		Email:     "user@example.com",
		CreatedAt: time.Now(),
		Role:      models.UserRoleCustomer,
	}

	payload := token.Payload{
		UserID:         user.ID.String(),
		UserRole:       string(user.Role),
		TwoFAEnabled:   user.TwoFAEnabled,
		EmailConfirmed: user.EmailConfirmed(),
	}

	userClaims := &token.UserClaims{
		Payload:   payload,
		TokenType: token.RefreshTokenType,
		ID:        uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	claims := &token.UserClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute))}

	suite.tokenManager.EXPECT().ValidateToken(tokenString).
		Return(userClaims, nil).Once()

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	suite.tokenRevocationRepo.EXPECT().Revoke(suite.ctx, userClaims.ID, userClaims.TokenType, userClaims.ExpiresAt.Time).
		Return(true, nil).Once()

	suite.tokenManager.EXPECT().GenerateAccessToken(payload).
		Return("access-token", claims, nil).Once()

	suite.tokenManager.EXPECT().GenerateRefreshToken(payload).
		Return("refresh-token", claims, nil).Once()

	response, err := suite.userService.RefreshToken(suite.ctx, tokenString)

	suite.NoError(err)
	suite.NotNil(response)
	suite.NotNil(response.TokenResponse)
	suite.Equal(response.TokenResponse.AccessToken, "access-token")
	suite.Equal(response.TokenResponse.RefreshToken, "refresh-token")
	suite.Equal(response.TokenResponse.TokenType, "Bearer")
	suite.Equal(claims.ExpiresAt.Unix(), response.TokenResponse.AccessTokenExpiresAt)
	suite.Equal(claims.ExpiresAt.Unix(), response.TokenResponse.RefreshTokenExpiresAt)
	suite.NotNil(response.User)
	suite.Equal(response.User.ID, user.ID)
}

func (suite *UserServiceTestSuite) TestRefreshToken_InvalidToken() {
	tokenString := "invalid-token"

	suite.tokenManager.EXPECT().ValidateToken(tokenString).
		Return(nil, &token.ErrInvalidToken{}).Once()

	response, err := suite.userService.RefreshToken(suite.ctx, tokenString)

	suite.Error(err)
	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidToken)
	suite.ErrorContains(err, "userService.RefreshToken")
}

func (suite *UserServiceTestSuite) TestRefreshToken_InvalidTokenType() {
	tokenString := "access-token"

	claims := &token.UserClaims{
		TokenType: token.AccessTokenType,
		ID:        uuid.NewString(),
	}

	suite.tokenManager.EXPECT().ValidateToken(tokenString).
		Return(claims, nil).Once()

	response, err := suite.userService.RefreshToken(suite.ctx, tokenString)

	suite.Error(err)
	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidTokenType)
	suite.ErrorContains(err, "userService.RefreshToken")
}

func (suite *UserServiceTestSuite) TestRefreshToken_InvalidUserID() {
	tokenString := "refresh-token"

	claims := &token.UserClaims{
		UserID:    "invalid-uuid",
		TokenType: token.RefreshTokenType,
		ID:        uuid.NewString(),
	}

	suite.tokenManager.EXPECT().ValidateToken(tokenString).
		Return(claims, nil).Once()

	response, err := suite.userService.RefreshToken(suite.ctx, tokenString)

	suite.Error(err)
	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidToken)
	suite.ErrorContains(err, "userService.RefreshToken")
}

func (suite *UserServiceTestSuite) TestRefreshToken_TokenAlreadyRevoked() {
	tokenString := "refresh-token"

	user := &models.User{
		ID: suite.userID,
	}

	claims := &token.UserClaims{
		UserID:    suite.userID.String(),
		TokenType: token.RefreshTokenType,
		ID:        uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	suite.tokenManager.EXPECT().ValidateToken(tokenString).
		Return(claims, nil).Once()

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	suite.tokenRevocationRepo.EXPECT().Revoke(suite.ctx, claims.ID, claims.TokenType, claims.ExpiresAt.Time).
		Return(false, nil).Once()

	response, err := suite.userService.RefreshToken(suite.ctx, tokenString)

	suite.Error(err)
	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidToken)
	suite.ErrorContains(err, "userService.RefreshToken")
}

func (suite *UserServiceTestSuite) TestRefreshToken_ExpiredDuringRefresh() {
	const tokenString = "refresh-token"
	claims := &token.UserClaims{
		UserID:    suite.userID.String(),
		TokenType: token.RefreshTokenType,
		ID:        uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Second)),
	}

	suite.tokenManager.EXPECT().ValidateToken(tokenString).
		Return(claims, nil).Once()

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(&models.User{ID: suite.userID}, nil).Once()

	suite.tokenRevocationRepo.EXPECT().Revoke(suite.ctx, claims.ID, claims.TokenType, claims.ExpiresAt.Time).
		Return(false, nil).Once()

	response, err := suite.userService.RefreshToken(suite.ctx, tokenString)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidToken)
	suite.ErrorContains(err, "userService.RefreshToken")
}

func (suite *UserServiceTestSuite) TestRefreshToken_UserNotFound() {
	tokenString := "refresh-token"

	claims := &token.UserClaims{
		UserID:    suite.userID.String(),
		TokenType: token.RefreshTokenType,
		ID:        uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	suite.tokenManager.EXPECT().ValidateToken(tokenString).
		Return(claims, nil).Once()

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.userService.RefreshToken(suite.ctx, tokenString)

	suite.Error(err)
	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.RefreshToken")
}

func (suite *UserServiceTestSuite) TestRefreshToken_UserProfileDeleted() {
	tokenString := "refresh-token"

	claims := &token.UserClaims{
		UserID:    suite.userID.String(),
		TokenType: token.RefreshTokenType,
		ID:        uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	user := &models.User{
		ID:        suite.userID,
		DeletedAt: gorm.DeletedAt{Time: time.Now(), Valid: true},
	}

	suite.tokenManager.EXPECT().ValidateToken(tokenString).
		Return(claims, nil).Once()

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	response, err := suite.userService.RefreshToken(suite.ctx, tokenString)

	suite.Error(err)
	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserProfileDeleted)
	suite.ErrorContains(err, "userService.RefreshToken")
}
