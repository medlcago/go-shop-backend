package handlers_test

import (
	"context"
	"errors"
	"go-shop-backend/internal/models"
	repoMocks "go-shop-backend/internal/repository/mocks"
	"go-shop-backend/internal/upload/handlers"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/auth"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
)

type ProductImageHandlerTestSuite struct {
	suite.Suite
	productRepo *repoMocks.MockProductRepository
	uploadRepo  *repoMocks.MockUploadRepository
	handler     *handlers.ProductImageHandler

	ctx        context.Context
	entityID   uuid.UUID
	entityType string
	maxImages  int64
}

func (suite *ProductImageHandlerTestSuite) SetupTest() {
	suite.productRepo = repoMocks.NewMockProductRepository(suite.T())
	suite.uploadRepo = repoMocks.NewMockUploadRepository(suite.T())
	suite.maxImages = 5
	suite.handler = handlers.NewProductImageHandler(suite.productRepo, suite.uploadRepo, suite.maxImages)

	suite.ctx = auth.WithUser(context.Background(), auth.User{Role: string(models.UserRoleSeller)})
	suite.entityID = uuid.New()
	suite.entityType = string(models.EntityTypeProduct)
}

func TestProductImageHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(ProductImageHandlerTestSuite))
}

// ==================== CheckAccess Tests ====================

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_SuccessAsSeller() {
	suite.productRepo.EXPECT().Exists(suite.ctx, suite.entityID).
		Return(true, nil).Once()

	suite.uploadRepo.EXPECT().Count(suite.ctx, suite.entityType, suite.entityID).
		Return(suite.maxImages-1, nil).Once()

	err := suite.handler.CheckAccess(suite.ctx, suite.entityType, suite.entityID)
	suite.NoError(err)
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_SuccessAsAdmin() {
	ctx := auth.WithUser(context.Background(), auth.User{Role: string(models.UserRoleAdmin)})

	suite.productRepo.EXPECT().Exists(ctx, suite.entityID).
		Return(true, nil).Once()

	suite.uploadRepo.EXPECT().Count(ctx, suite.entityType, suite.entityID).
		Return(0, nil).Once()

	err := suite.handler.CheckAccess(ctx, suite.entityType, suite.entityID)
	suite.NoError(err)
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_InvalidEntityID() {
	err := suite.handler.CheckAccess(suite.ctx, suite.entityType, uuid.Nil)

	suite.ErrorIs(err, apperror.ErrInvalidEntityType)
	suite.ErrorContains(err, "ProductImageHandler.CheckAccess")
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_InvalidEntityType() {
	err := suite.handler.CheckAccess(suite.ctx, "categories", suite.entityID)

	suite.ErrorIs(err, apperror.ErrInvalidEntityType)
	suite.ErrorContains(err, "ProductImageHandler.CheckAccess")
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_MissingUser() {
	err := suite.handler.CheckAccess(context.Background(), suite.entityType, suite.entityID)

	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "ProductImageHandler.CheckAccess")
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_ForbiddenRole() {
	ctx := auth.WithUser(context.Background(), auth.User{Role: string(models.UserRoleCustomer)})

	err := suite.handler.CheckAccess(ctx, suite.entityType, suite.entityID)

	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "ProductImageHandler.CheckAccess")
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_ProductExistsError() {
	expectedErr := errors.New("check product existence failed")

	suite.productRepo.EXPECT().Exists(suite.ctx, suite.entityID).
		Return(false, expectedErr).Once()

	err := suite.handler.CheckAccess(suite.ctx, suite.entityType, suite.entityID)

	suite.ErrorIs(err, expectedErr)
	suite.ErrorContains(err, "ProductImageHandler.CheckAccess")
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_ProductNotFound() {
	suite.productRepo.EXPECT().Exists(suite.ctx, suite.entityID).
		Return(false, nil).Once()

	err := suite.handler.CheckAccess(suite.ctx, suite.entityType, suite.entityID)

	suite.ErrorIs(err, apperror.ErrProductNotFound)
	suite.ErrorContains(err, "ProductImageHandler.CheckAccess")
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_UploadCountError() {
	expectedErr := errors.New("count uploads failed")

	suite.productRepo.EXPECT().Exists(suite.ctx, suite.entityID).
		Return(true, nil).Once()

	suite.uploadRepo.EXPECT().Count(suite.ctx, suite.entityType, suite.entityID).
		Return(0, expectedErr).Once()

	err := suite.handler.CheckAccess(suite.ctx, suite.entityType, suite.entityID)

	suite.ErrorIs(err, expectedErr)
	suite.ErrorContains(err, "ProductImageHandler.CheckAccess")
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_ImageLimitReached() {
	suite.productRepo.EXPECT().Exists(suite.ctx, suite.entityID).
		Return(true, nil).Once()

	suite.uploadRepo.EXPECT().Count(suite.ctx, suite.entityType, suite.entityID).
		Return(suite.maxImages, nil).Once()

	err := suite.handler.CheckAccess(suite.ctx, suite.entityType, suite.entityID)

	suite.ErrorIs(err, apperror.ErrProductImageLimitExceeded)
	suite.ErrorContains(err, "ProductImageHandler.CheckAccess")
}

func (suite *ProductImageHandlerTestSuite) TestCheckAccess_ImageLimitExceeded() {
	suite.productRepo.EXPECT().Exists(suite.ctx, suite.entityID).
		Return(true, nil).Once()

	suite.uploadRepo.EXPECT().Count(suite.ctx, suite.entityType, suite.entityID).
		Return(suite.maxImages+1, nil).Once()

	err := suite.handler.CheckAccess(suite.ctx, suite.entityType, suite.entityID)

	suite.ErrorIs(err, apperror.ErrProductImageLimitExceeded)
	suite.ErrorContains(err, "ProductImageHandler.CheckAccess")
}
