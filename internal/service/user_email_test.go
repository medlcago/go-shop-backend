package service

import (
	"context"
	"errors"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/internal/tasks"
	"go-shop-backend/pkg/apperror"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// ==================== SendEmailConfirmationCode Tests ====================

func (suite *UserServiceTestSuite) TestSendEmailConfirmationCode_Success() {
	user := &models.User{
		ID:    suite.userID,
		Email: "test@example.com",
	}

	var code string

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.emailConfirmationCodeRepo.EXPECT().CreateIfAbsent(suite.ctx, suite.userID, mock.AnythingOfType("string"), suite.userEmailConfig.ConfirmationCodeTTL).
		Run(func(_ context.Context, _ uuid.UUID, generated string, _ time.Duration) { code = generated }).
		Return(true, nil).Once()

	suite.notificationTask.EXPECT().SendEmailConfirmationCode(suite.ctx, mock.MatchedBy(func(payload tasks.SendEmailConfirmationCodePayload) bool {
		return payload.Email == user.Email && payload.Code == code && code != ""
	})).
		Return(nil).Once()

	response, err := suite.userService.SendEmailConfirmationCode(suite.ctx, suite.userID)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(response.ExpiresIn, int(suite.userEmailConfig.ConfirmationCodeTTL.Seconds()))
}

func (suite *UserServiceTestSuite) TestSendEmailConfirmationCode_EmailConfirmationCodeAlreadySent() {
	user := &models.User{
		ID:    suite.userID,
		Email: "test@example.com",
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.emailConfirmationCodeRepo.EXPECT().CreateIfAbsent(suite.ctx, suite.userID, mock.AnythingOfType("string"), suite.userEmailConfig.ConfirmationCodeTTL).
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

func (suite *UserServiceTestSuite) TestSendEmailConfirmationCode_QueueError() {
	for _, tt := range []struct {
		name       string
		err        error
		deleteCode bool
	}{
		{name: "not submitted", err: tasks.ErrEmailConfirmationNotQueued, deleteCode: true},
		{name: "submission unknown", err: context.DeadlineExceeded},
	} {
		suite.Run(tt.name, func() {
			user := &models.User{ID: suite.userID, Email: "test@example.com"}
			var code string

			suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{}).
				Return(user, nil).Once()

			suite.emailConfirmationCodeRepo.EXPECT().
				CreateIfAbsent(suite.ctx, suite.userID, mock.AnythingOfType("string"), suite.userEmailConfig.ConfirmationCodeTTL).
				Run(func(_ context.Context, _ uuid.UUID, generated string, _ time.Duration) { code = generated }).
				Return(true, nil).Once()

			suite.notificationTask.EXPECT().SendEmailConfirmationCode(suite.ctx, mock.MatchedBy(func(payload tasks.SendEmailConfirmationCodePayload) bool {
				return payload.Email == user.Email && payload.Code == code && code != ""
			})).Return(tt.err).Once()

			if tt.deleteCode {
				suite.emailConfirmationCodeRepo.EXPECT().DeleteIfMatches(mock.Anything, suite.userID, mock.MatchedBy(func(input string) bool {
					return input == code && code != ""
				})).Return(nil).Once()
			}

			response, err := suite.userService.SendEmailConfirmationCode(suite.ctx, suite.userID)

			suite.Nil(response)
			suite.ErrorIs(err, tt.err)
			suite.ErrorContains(err, "userService.SendEmailConfirmationCode")
		})
	}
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

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	getCode := suite.emailConfirmationCodeRepo.EXPECT().Get(suite.ctx, suite.userID).
		Return(req.Code, nil).Once()

	var confirmedAt time.Time
	markConfirmed := suite.userRepo.EXPECT().MarkEmailConfirmed(suite.ctx, suite.userID, mock.AnythingOfType("time.Time")).
		Run(func(_ context.Context, _ uuid.UUID, timestamp time.Time) { confirmedAt = timestamp }).
		Return(true, nil).Once()

	deleteCode := suite.emailConfirmationCodeRepo.EXPECT().DeleteIfMatches(mock.Anything, suite.userID, req.Code).
		Return(nil).Once()

	mock.InOrder(getCode, markConfirmed, deleteCode)

	response, err := suite.userService.ConfirmEmail(suite.ctx, suite.userID, req)

	suite.NoError(err)
	suite.NotNil(response)
	suite.True(response.OK)
	suite.Equal(confirmedAt.Format(time.RFC3339), response.EmailConfirmedAt)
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

func (suite *UserServiceTestSuite) TestConfirmEmail_MarkEmailConfirmedFails() {
	dbErr := errors.New("database unavailable")
	for _, tt := range []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{name: "database error", repoErr: dbErr, wantErr: dbErr},
		{name: "already confirmed concurrently", wantErr: apperror.ErrEmailAlreadyConfirmed},
	} {
		suite.Run(tt.name, func() {
			req := dto.ConfirmEmailRequest{Code: "123456"}
			user := &models.User{ID: suite.userID}

			suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{}).
				Return(user, nil).Once()

			suite.emailConfirmationCodeRepo.EXPECT().Get(suite.ctx, suite.userID).
				Return(req.Code, nil).Once()

			suite.userRepo.EXPECT().MarkEmailConfirmed(suite.ctx, suite.userID, mock.AnythingOfType("time.Time")).
				Return(false, tt.repoErr).Once()

			response, err := suite.userService.ConfirmEmail(suite.ctx, suite.userID, req)

			suite.Nil(response)
			suite.ErrorIs(err, tt.wantErr)
			suite.ErrorContains(err, "userService.ConfirmEmail")
		})
	}
}

func (suite *UserServiceTestSuite) TestConfirmEmail_InvalidCode_CodeNotFound() {
	req := dto.ConfirmEmailRequest{
		Code: "123456",
	}

	user := &models.User{
		ID:    suite.userID,
		Email: "test@example.com",
	}

	suite.userRepo.EXPECT().GetByID(suite.ctx, suite.userID, repository.GetUserFilter{IncludeDeleted: false}).
		Return(user, nil).Once()

	suite.emailConfirmationCodeRepo.EXPECT().Get(suite.ctx, suite.userID).
		Return("", repository.ErrRecordNotFound).Once()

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

	suite.emailConfirmationCodeRepo.EXPECT().Get(suite.ctx, suite.userID).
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
