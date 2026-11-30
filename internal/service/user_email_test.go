package service

import (
	"errors"
	"fmt"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/internal/tasks"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/cache"

	"github.com/stretchr/testify/mock"
)

// ==================== SendEmailConfirmationCode Tests ====================

func (suite *UserServiceTestSuite) TestSendEmailConfirmationCode_Success() {
	user := &models.User{
		ID:    suite.userID,
		Email: "test@example.com",
	}

	cacheKey := emailConfirmationCacheKey(suite.userID)

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.cache.EXPECT().SetNX(suite.ctx, cacheKey, mock.AnythingOfType("string"), suite.userEmailConfig.EmailConfirmationCodeTTL).
		Return(true, nil).Once()

	suite.notificationTask.EXPECT().SendEmailConfirmationCode(suite.ctx, mock.MatchedBy(func(payload tasks.SendEmailConfirmationCodePayload) bool {
		return payload.Email == user.Email && payload.Code != ""
	})).
		Return(nil).Once()

	response, err := suite.userService.SendEmailConfirmationCode(suite.ctx, suite.userID)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(response.ExpiresIn, int(suite.userEmailConfig.EmailConfirmationCodeTTL.Seconds()))
}

func (suite *UserServiceTestSuite) TestSendEmailConfirmationCode_EmailConfirmationCodeAlreadySent() {
	user := &models.User{
		ID:    suite.userID,
		Email: "test@example.com",
	}

	cacheKey := emailConfirmationCacheKey(suite.userID)

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.cache.EXPECT().SetNX(suite.ctx, cacheKey, mock.AnythingOfType("string"), suite.userEmailConfig.EmailConfirmationCodeTTL).
		Return(false, nil).Once()

	response, err := suite.userService.SendEmailConfirmationCode(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrEmailConfirmationCodeAlreadySent)
	suite.ErrorContains(err, "userService.SendEmailConfirmationCode")
}

func (suite *UserServiceTestSuite) TestSendEmailConfirmationCode_EmailAlreadyConfirmed() {
	user := &models.User{
		ID:               suite.userID,
		Email:            "test@example.com",
		EmailConfirmedAt: new(time.Now()),
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	response, err := suite.userService.SendEmailConfirmationCode(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrEmailAlreadyConfirmed)
	suite.ErrorContains(err, "userService.SendEmailConfirmationCode")
}

func (suite *UserServiceTestSuite) TestSendEmailConfirmationCode_UserNotFound() {
	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.userService.SendEmailConfirmationCode(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.SendEmailConfirmationCode")
}

func (suite *UserServiceTestSuite) TestSendEmailConfirmationCode_InternalError() {
	dbError := errors.New("database error")

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(nil, dbError).Once()

	response, err := suite.userService.SendEmailConfirmationCode(suite.ctx, suite.userID)

	suite.Nil(response)
	suite.ErrorIs(err, dbError)
	suite.ErrorContains(err, "userService.SendEmailConfirmationCode")
}

// ==================== ConfirmEmail Tests ====================

func (suite *UserServiceTestSuite) TestConfirmEmail_Success() {
	req := dto.ConfirmEmailRequest{
		Code: "123456",
	}

	user := &models.User{
		ID:    suite.userID,
		Email: "test@example.com",
	}

	cacheKey := fmt.Sprintf("email_confirmation:%s", suite.userID)

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.cache.EXPECT().Get(suite.ctx, cacheKey).
		Return(req.Code, nil).Once()

	suite.cache.EXPECT().Delete(suite.ctx, cacheKey).
		Return(nil).Once()

	suite.userRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(user *models.User) bool {
		return user.EmailConfirmed()
	})).
		Return(nil).Once()

	response, err := suite.userService.ConfirmEmail(suite.ctx, suite.userID, req)

	suite.NoError(err)
	suite.NotNil(response)
	suite.True(response.OK)
	suite.NotNil(user.EmailConfirmedAt)
	suite.Equal(user.EmailConfirmedAt.Format(time.RFC3339), response.EmailConfirmedAt)
}

func (suite *UserServiceTestSuite) TestConfirmEmail_EmailAlreadyConfirmed() {
	req := dto.ConfirmEmailRequest{
		Code: "123456",
	}

	user := &models.User{
		ID:               suite.userID,
		Email:            "test@example.com",
		EmailConfirmedAt: new(time.Now()),
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	response, err := suite.userService.ConfirmEmail(suite.ctx, suite.userID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrEmailAlreadyConfirmed)
	suite.ErrorContains(err, "userService.ConfirmEmail")
}

func (suite *UserServiceTestSuite) TestConfirmEmail_InvalidCode_CacheMiss() {
	req := dto.ConfirmEmailRequest{
		Code: "123456",
	}

	user := &models.User{
		ID:    suite.userID,
		Email: "test@example.com",
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.cache.EXPECT().Get(suite.ctx, mock.AnythingOfType("string")).
		Return("", cache.ErrCacheMiss).Once()

	response, err := suite.userService.ConfirmEmail(suite.ctx, suite.userID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidCode)
	suite.ErrorContains(err, "userService.ConfirmEmail")
}

func (suite *UserServiceTestSuite) TestConfirmEmail_InvalidCode() {
	req := dto.ConfirmEmailRequest{
		Code: "123456",
	}

	user := &models.User{
		ID:    suite.userID,
		Email: "test@example.com",
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.cache.EXPECT().Get(suite.ctx, mock.AnythingOfType("string")).
		Return("123321", nil).Once()

	response, err := suite.userService.ConfirmEmail(suite.ctx, suite.userID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInvalidCode)
	suite.ErrorContains(err, "userService.ConfirmEmail")
}

func (suite *UserServiceTestSuite) TestConfirmEmail_UserNotFound() {
	req := dto.ConfirmEmailRequest{
		Code: "123456",
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.userService.ConfirmEmail(suite.ctx, suite.userID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrUserNotFound)
	suite.ErrorContains(err, "userService.ConfirmEmail")
}
