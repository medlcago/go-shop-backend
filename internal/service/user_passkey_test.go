package service

import (
	"context"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/passkey"
	"go-shop-backend/pkg/token"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// ==================== BeginPasskeyRegistration Tests ====================

func (suite *UserServiceTestSuite) TestBeginPasskeyRegistration_Success() {
	user := &models.User{
		ID: suite.userID,
	}

	sid := "test123"

	credentialCreation := &passkey.CredentialCreation{}

	passkeys := []models.PasskeyCredential{{ID: suite.passkeyID}}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.passkeyRepo.EXPECT().GetListByUser(suite.ctx, suite.userID).
		Return(passkeys, nil).Once()

	suite.passkeyManager.EXPECT().BeginRegistration(suite.ctx, user).
		Return(credentialCreation, sid, nil).Once()

	response, err := suite.userService.BeginPasskeyRegistration(suite.ctx, suite.userID)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(sid, response.SessionID)
	suite.Equal(user.Passkeys, passkeys)
}

func (suite *UserServiceTestSuite) TestBeginPasskeyRegistration_UserNotFound() {
	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.userService.BeginPasskeyRegistration(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.BeginPasskeyRegistration")
}

// ==================== FinishPasskeyRegistration Tests ====================

func (suite *UserServiceTestSuite) TestFinishPasskeyRegistration_Success() {
	user := &models.User{
		ID: suite.userID,
	}

	sid := "test123"

	credential := &passkey.Credential{
		ID: []byte{1, 2, 3},
	}

	passkeys := []models.PasskeyCredential{{ID: suite.passkeyID}}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.passkeyRepo.EXPECT().GetListByUser(suite.ctx, suite.userID).
		Return(passkeys, nil).Once()

	suite.passkeyManager.EXPECT().FinishRegistration(suite.ctx, user, sid, mock.AnythingOfType("[]uint8")).
		Return(credential, nil).Once()

	suite.passkeyRepo.EXPECT().Create(suite.ctx, mock.MatchedBy(func(passkeyCredential *models.PasskeyCredential) bool {
		return suite.Equal(passkeyCredential.UserID, user.ID) &&
			suite.Equal(passkeyCredential.CredentialID, credential.ID) &&
			suite.Equal(passkeyCredential.Credential, *credential) &&
			suite.NotNil(passkeyCredential.LastUsedAt)
	})).Return(nil).Once()

	err := suite.userService.FinishPasskeyRegistration(suite.ctx, suite.userID, sid, []byte("test"))

	suite.NoError(err)
	suite.Equal(user.Passkeys, passkeys)
}

func (suite *UserServiceTestSuite) TestFinishPasskeyRegistration_UserNotFound() {
	sid := "test123"

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(nil, repository.ErrRecordNotFound).Once()

	err := suite.userService.FinishPasskeyRegistration(suite.ctx, suite.userID, sid, []byte("test"))

	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.FinishPasskeyRegistration")
}

func (suite *UserServiceTestSuite) TestFinishPasskeyRegistration_SessionNotFound() {
	user := &models.User{
		ID: suite.userID,
	}

	sid := "test123"

	passkeys := []models.PasskeyCredential{{ID: suite.passkeyID}}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.passkeyRepo.EXPECT().GetListByUser(suite.ctx, suite.userID).
		Return(passkeys, nil).Once()

	suite.passkeyManager.EXPECT().FinishRegistration(suite.ctx, user, sid, mock.AnythingOfType("[]uint8")).
		Return(nil, passkey.ErrSessionNotFound).Once()

	err := suite.userService.FinishPasskeyRegistration(suite.ctx, suite.userID, sid, []byte("test"))

	suite.ErrorIs(err, apperror.ErrInvalidCredentials)
	suite.ErrorContains(err, "userService.FinishPasskeyRegistration")
}

// ==================== BeginPasskeyLogin Tests ====================

func (suite *UserServiceTestSuite) TestBeginPasskeyLogin_Success() {
	credential := &passkey.CredentialAssertion{}

	sid := "test123"

	suite.passkeyManager.EXPECT().BeginDiscoverableLogin(suite.ctx).
		Return(credential, sid, nil).Once()

	response, err := suite.userService.BeginPasskeyLogin(suite.ctx)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(sid, response.SessionID)
}

// ==================== FinishPasskeyLogin Tests ====================

func (suite *UserServiceTestSuite) TestFinishPasskeyLogin_Success() {
	validatedCredential := &passkey.Credential{
		ID: []byte{1, 2, 3},
	}

	user := &models.User{
		ID: suite.userID,
	}

	passkeyCredential := &models.PasskeyCredential{
		ID: suite.passkeyID,
	}

	sid := "test123"

	claims := &token.UserClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute))}

	payload := token.Payload{
		UserID:         user.ID.String(),
		UserRole:       string(user.Role),
		EmailConfirmed: user.EmailConfirmed(),
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	suite.passkeyRepo.EXPECT().GetListByUser(suite.ctx, suite.userID).
		Return([]models.PasskeyCredential{*passkeyCredential}, nil).Once()

	suite.passkeyManager.EXPECT().
		FinishDiscoverableLogin(
			suite.ctx,
			mock.AnythingOfType("webauthn.DiscoverableUserHandler"),
			sid,
			mock.AnythingOfType("[]uint8"),
		).
		RunAndReturn(func(ctx context.Context, handler passkey.DiscoverableUserHandler, sessionID string, data []byte) (passkey.User, *passkey.Credential, error) {
			resolvedUser, err := handler(validatedCredential.ID, suite.userID[:])
			if err != nil {
				return nil, nil, err
			}

			return resolvedUser, validatedCredential, nil
		}).Once()

	suite.passkeyRepo.EXPECT().GetByCredentialID(suite.ctx, validatedCredential.ID).
		Return(passkeyCredential, nil).Once()

	suite.passkeyRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(passkey *models.PasskeyCredential) bool {
		return suite.Equal(passkey.Credential, *validatedCredential) && suite.NotNil(passkey.LastUsedAt)
	})).Return(nil).Once()

	suite.tokenManager.EXPECT().GenerateAccessToken(payload).
		Return("accessToken", claims, nil).Once()

	suite.tokenManager.EXPECT().GenerateRefreshToken(payload).
		Return("refreshToken", claims, nil).Once()

	response, err := suite.userService.FinishPasskeyLogin(suite.ctx, sid, []byte("test"))

	suite.NoError(err)
	suite.NotNil(response)
	suite.NotNil(response.User)
	suite.Equal(response.User.ID, suite.userID)
}

func (suite *UserServiceTestSuite) TestFinishPasskeyLogin_UserProfileDeleted() {
	sid := "test123"

	validatedCredential := &passkey.Credential{
		ID: []byte{1, 2, 3},
	}

	user := &models.User{
		ID:        suite.userID,
		DeletedAt: gorm.DeletedAt{Time: time.Now(), Valid: true},
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: true}).
		Return(user, nil).Once()

	suite.passkeyManager.EXPECT().
		FinishDiscoverableLogin(
			suite.ctx,
			mock.AnythingOfType("webauthn.DiscoverableUserHandler"),
			sid,
			mock.AnythingOfType("[]uint8"),
		).
		RunAndReturn(func(ctx context.Context, handler passkey.DiscoverableUserHandler, sessionID string, data []byte) (passkey.User, *passkey.Credential, error) {
			resolvedUser, err := handler(validatedCredential.ID, suite.userID[:])
			if err != nil {
				return nil, nil, err
			}

			return resolvedUser, validatedCredential, nil
		}).Once()

	response, err := suite.userService.FinishPasskeyLogin(suite.ctx, sid, []byte("test"))

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserProfileDeleted)
	suite.ErrorContains(err, "userService.FinishPasskeyLogin")
}

func (suite *UserServiceTestSuite) TestFinishPasskeyLogin_SessionNotFound() {
	sid := "test123"

	suite.passkeyManager.EXPECT().
		FinishDiscoverableLogin(
			suite.ctx,
			mock.AnythingOfType("webauthn.DiscoverableUserHandler"),
			sid,
			mock.AnythingOfType("[]uint8"),
		).
		RunAndReturn(func(ctx context.Context, handler passkey.DiscoverableUserHandler, sessionID string, data []byte) (passkey.User, *passkey.Credential, error) {
			return nil, nil, passkey.ErrSessionNotFound
		}).Once()

	response, err := suite.userService.FinishPasskeyLogin(suite.ctx, sid, []byte("test"))

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidCredentials)
	suite.ErrorContains(err, "userService.FinishPasskeyLogin")
}

// ==================== UpdatePasskeyName Tests ====================

func (suite *UserServiceTestSuite) TestUpdatePasskeyName_Success() {
	req := dto.UpdatePasskeyNameRequest{
		Name: "test  Windows Hello    123",
	}

	userPasskey := &models.PasskeyCredential{
		ID:     suite.passkeyID,
		UserID: suite.userID,
	}

	suite.passkeyRepo.EXPECT().GetByUser(suite.ctx, suite.passkeyID, suite.userID).
		Return(userPasskey, nil).Once()

	suite.passkeyRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(passkey *models.PasskeyCredential) bool {
		return passkey.Name != nil && *passkey.Name == "TEST WINDOWS HELLO 123"
	})).Return(nil).Once()

	err := suite.userService.UpdatePasskeyName(suite.ctx, suite.passkeyID, suite.userID, req)
	suite.NoError(err)
}

func (suite *UserServiceTestSuite) TestUpdatePasskeyName_UserNotOwner() {
	suite.passkeyRepo.EXPECT().GetByUser(suite.ctx, suite.passkeyID, suite.userID).
		Return(nil, repository.ErrRecordNotFound).Once()

	err := suite.userService.UpdatePasskeyName(suite.ctx, suite.passkeyID, suite.userID, dto.UpdatePasskeyNameRequest{Name: "test"})

	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "userService.UpdatePasskeyName")
}

// ==================== DeletePasskey Tests ====================

func (suite *UserServiceTestSuite) TestDeletePasskey_Success() {
	suite.passkeyRepo.EXPECT().Delete(suite.ctx, suite.passkeyID, suite.userID).
		Return(nil).Once()

	err := suite.userService.DeletePasskey(suite.ctx, suite.passkeyID, suite.userID)
	suite.NoError(err)
}

func (suite *UserServiceTestSuite) TestDeletePasskey_UserNotOwner() {
	suite.passkeyRepo.EXPECT().Delete(suite.ctx, suite.passkeyID, suite.userID).
		Return(repository.ErrRecordNotFound).Once()

	err := suite.userService.DeletePasskey(suite.ctx, suite.passkeyID, suite.userID)

	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "userService.DeletePasskey")
}
