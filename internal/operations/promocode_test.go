package operations

import (
	"context"
	"errors"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	repoMocks "go-shop-backend/internal/repository/mocks"
	"go-shop-backend/pkg/apperror"
	databaseMocks "go-shop-backend/pkg/database/mocks"
	"go-shop-backend/pkg/testutils"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type PromocodeServiceTestSuite struct {
	suite.Suite
	promocodeRepo *repoMocks.MockPromocodeRepository
	usageRepo     *repoMocks.MockUserPromocodeUsageRepository
	txManager     *databaseMocks.MockTxManager
	service       *promocodeService

	ctx     context.Context
	userID  uuid.UUID
	orderID uuid.UUID
	promo   models.Promocode
}

func (suite *PromocodeServiceTestSuite) SetupTest() {
	suite.promocodeRepo = repoMocks.NewMockPromocodeRepository(suite.T())
	suite.usageRepo = repoMocks.NewMockUserPromocodeUsageRepository(suite.T())
	suite.txManager = databaseMocks.NewMockTxManager(suite.T())
	suite.service = NewPromocodeService(suite.promocodeRepo, suite.usageRepo, suite.txManager)

	suite.ctx = context.Background()
	suite.userID = uuid.New()
	suite.orderID = uuid.New()
	suite.promo = models.Promocode{
		ID:            uuid.New(),
		Code:          "SALE",
		DiscountType:  models.DiscountFixed,
		DiscountValue: 150,
		IsActive:      true,
	}
}

func TestPromocodeServiceTestSuite(t *testing.T) {
	suite.Run(t, new(PromocodeServiceTestSuite))
}

// ==================== ValidateAndCalculate Tests ====================

func (suite *PromocodeServiceTestSuite) TestValidateAndCalculate_Success() {
	suite.promo.MinOrderAmount = 1000
	suite.promo.UsedCount = 1

	suite.promocodeRepo.EXPECT().GetByCode(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().IsUsedByUser(suite.ctx, suite.userID, suite.promo.ID).
		Return(false, nil).Once()

	promo, discount, err := suite.service.ValidateAndCalculate(suite.ctx, suite.userID, " sale ", 1000)

	suite.NoError(err)
	suite.Equal(&suite.promo, promo)
	suite.Equal(int64(150), discount)
}

func (suite *PromocodeServiceTestSuite) TestValidateAndCalculate_UnavailablePromocode() {
	expiresAt := time.Now().Add(-time.Hour)
	tests := []struct {
		name   string
		change func(*models.Promocode)
		err    error
	}{
		{"expired", func(promo *models.Promocode) { promo.ExpiresAt = &expiresAt }, apperror.ErrPromocodeExpired},
		{"inactive", func(promo *models.Promocode) { promo.IsActive = false }, apperror.ErrPromocodeInactive},
		{"usage limit exceeded", func(promo *models.Promocode) { promo.MaxUses, promo.UsedCount = 1, 1 }, apperror.ErrPromocodeUsageLimitExceeded},
		{"order amount below minimum", func(promo *models.Promocode) { promo.MinOrderAmount = 1001 }, apperror.ErrOrderAmountBelowMinimum},
		{"zero discount", func(promo *models.Promocode) { promo.DiscountValue = 0 }, apperror.ErrPromocodeNoDiscount},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			promo := suite.promo
			tt.change(&promo)

			suite.promocodeRepo.EXPECT().GetByCode(suite.ctx, promo.Code, repository.GetPromocodeFilter{
				IncludeDeleted: false,
			}).
				Return(&promo, nil).Once()

			response, discount, err := suite.service.ValidateAndCalculate(suite.ctx, suite.userID, promo.Code, 1000)

			suite.Nil(response)
			suite.Zero(discount)
			suite.ErrorIs(err, tt.err)
			suite.ErrorContains(err, "promocode.service.ValidateAndCalculate")
		})
	}
}

func (suite *PromocodeServiceTestSuite) TestValidateAndCalculate_PromocodeNotFound() {
	suite.promocodeRepo.EXPECT().GetByCode(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, discount, err := suite.service.ValidateAndCalculate(suite.ctx, suite.userID, suite.promo.Code, 1000)

	suite.Nil(response)
	suite.Zero(discount)
	suite.ErrorIs(err, apperror.ErrPromocodeNotFound)
	suite.ErrorContains(err, "promocode.service.ValidateAndCalculate")
}

func (suite *PromocodeServiceTestSuite) TestValidateAndCalculate_GetByCodeError() {
	repoErr := errors.New("repo error")
	suite.promocodeRepo.EXPECT().GetByCode(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(nil, repoErr).Once()

	response, discount, err := suite.service.ValidateAndCalculate(suite.ctx, suite.userID, suite.promo.Code, 1000)

	suite.Nil(response)
	suite.Zero(discount)
	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "promocode.service.ValidateAndCalculate")
}

func (suite *PromocodeServiceTestSuite) TestValidateAndCalculate_AlreadyUsed() {
	suite.promocodeRepo.EXPECT().GetByCode(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().IsUsedByUser(suite.ctx, suite.userID, suite.promo.ID).
		Return(true, nil).Once()

	response, discount, err := suite.service.ValidateAndCalculate(suite.ctx, suite.userID, suite.promo.Code, 1000)

	suite.Nil(response)
	suite.Zero(discount)
	suite.ErrorIs(err, apperror.ErrPromocodeAlreadyUsed)
	suite.ErrorContains(err, "promocode.service.ValidateAndCalculate")
}

func (suite *PromocodeServiceTestSuite) TestValidateAndCalculate_IsUsedByUserError() {
	repoErr := errors.New("repo error")

	suite.promocodeRepo.EXPECT().GetByCode(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().IsUsedByUser(suite.ctx, suite.userID, suite.promo.ID).
		Return(false, repoErr).Once()

	response, discount, err := suite.service.ValidateAndCalculate(suite.ctx, suite.userID, suite.promo.Code, 1000)

	suite.Nil(response)
	suite.Zero(discount)
	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "promocode.service.ValidateAndCalculate")
}

// ==================== Apply Tests ====================

func (suite *PromocodeServiceTestSuite) TestApply_Success() {
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().IsUsedByUser(suite.ctx, suite.userID, suite.promo.ID).
		Return(false, nil).Once()

	suite.usageRepo.EXPECT().Create(suite.ctx, &models.UserPromocodeUsage{
		UserID:      suite.userID,
		PromocodeID: suite.promo.ID,
		OrderID:     suite.orderID,
	}).Return(nil).Once()

	suite.promocodeRepo.EXPECT().IncrementUsedCount(suite.ctx, suite.promo.ID).
		Return(nil).Once()

	discount, err := suite.service.Apply(suite.ctx, suite.orderID, suite.userID, " sale ", 1000)

	suite.NoError(err)
	suite.Equal(int64(150), discount)
}

func (suite *PromocodeServiceTestSuite) TestApply_PromocodeNotFound() {
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(nil, repository.ErrRecordNotFound).Once()

	discount, err := suite.service.Apply(suite.ctx, suite.orderID, suite.userID, suite.promo.Code, 1000)

	suite.Zero(discount)
	suite.ErrorIs(err, apperror.ErrPromocodeNotFound)
	suite.ErrorContains(err, "promocode.service.Apply")
}

func (suite *PromocodeServiceTestSuite) TestApply_GetByCodeForUpdateError() {
	repoErr := errors.New("repo error")
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(nil, repoErr).Once()

	discount, err := suite.service.Apply(suite.ctx, suite.orderID, suite.userID, suite.promo.Code, 1000)

	suite.Zero(discount)
	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "promocode.service.Apply")
}

func (suite *PromocodeServiceTestSuite) TestApply_AlreadyUsed() {
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().IsUsedByUser(suite.ctx, suite.userID, suite.promo.ID).
		Return(true, nil).Once()

	discount, err := suite.service.Apply(suite.ctx, suite.orderID, suite.userID, suite.promo.Code, 1000)

	suite.Zero(discount)
	suite.ErrorIs(err, apperror.ErrPromocodeAlreadyUsed)
	suite.ErrorContains(err, "promocode.service.Apply")
}

func (suite *PromocodeServiceTestSuite) TestApply_CreateUsageError() {
	repoErr := errors.New("repo error")
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().IsUsedByUser(suite.ctx, suite.userID, suite.promo.ID).
		Return(false, nil).Once()

	suite.usageRepo.EXPECT().Create(suite.ctx, &models.UserPromocodeUsage{
		UserID:      suite.userID,
		PromocodeID: suite.promo.ID,
		OrderID:     suite.orderID,
	}).Return(repoErr).Once()

	discount, err := suite.service.Apply(suite.ctx, suite.orderID, suite.userID, suite.promo.Code, 1000)

	suite.Zero(discount)
	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "promocode.service.Apply")
}

func (suite *PromocodeServiceTestSuite) TestApply_IncrementUsedCountError() {
	repoErr := errors.New("repo error")
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: false,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().IsUsedByUser(suite.ctx, suite.userID, suite.promo.ID).
		Return(false, nil).Once()

	suite.usageRepo.EXPECT().Create(suite.ctx, &models.UserPromocodeUsage{
		UserID:      suite.userID,
		PromocodeID: suite.promo.ID,
		OrderID:     suite.orderID,
	}).Return(nil).Once()

	suite.promocodeRepo.EXPECT().IncrementUsedCount(suite.ctx, suite.promo.ID).
		Return(repoErr).Once()

	discount, err := suite.service.Apply(suite.ctx, suite.orderID, suite.userID, suite.promo.Code, 1000)

	suite.Zero(discount)
	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "promocode.service.Apply")
}

func (suite *PromocodeServiceTestSuite) TestApply_TransactionError() {
	txErr := errors.New("transaction error")
	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		Return(txErr).Once()

	discount, err := suite.service.Apply(suite.ctx, suite.orderID, suite.userID, suite.promo.Code, 1000)

	suite.Zero(discount)
	suite.ErrorIs(err, txErr)
	suite.ErrorContains(err, "promocode.service.Apply")
}

// ==================== Rollback Tests ====================

func (suite *PromocodeServiceTestSuite) TestRollback_Success() {
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: true,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().DeleteByOrderAndPromocode(suite.ctx, suite.orderID, suite.promo.ID).
		Return(nil).Once()

	suite.promocodeRepo.EXPECT().DecrementUsedCount(suite.ctx, suite.promo.ID).
		Return(nil).Once()

	err := suite.service.Rollback(suite.ctx, " sale ", suite.orderID)
	suite.NoError(err)
}

func (suite *PromocodeServiceTestSuite) TestRollback_PromocodeNotFound() {
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: true,
	}).
		Return(nil, repository.ErrRecordNotFound).Once()

	err := suite.service.Rollback(suite.ctx, suite.promo.Code, suite.orderID)
	suite.NoError(err)
}

func (suite *PromocodeServiceTestSuite) TestRollback_UsageNotFound() {
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: true,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().DeleteByOrderAndPromocode(suite.ctx, suite.orderID, suite.promo.ID).
		Return(repository.ErrRecordNotFound).Once()

	err := suite.service.Rollback(suite.ctx, suite.promo.Code, suite.orderID)
	suite.NoError(err)
}

func (suite *PromocodeServiceTestSuite) TestRollback_GetByCodeForUpdateError() {
	repoErr := errors.New("repo error")
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: true,
	}).
		Return(nil, repoErr).Once()

	err := suite.service.Rollback(suite.ctx, suite.promo.Code, suite.orderID)

	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "promocode.service.Rollback")
}

func (suite *PromocodeServiceTestSuite) TestRollback_DeleteUsageError() {
	repoErr := errors.New("repo error")
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: true,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().DeleteByOrderAndPromocode(suite.ctx, suite.orderID, suite.promo.ID).
		Return(repoErr).Once()

	err := suite.service.Rollback(suite.ctx, suite.promo.Code, suite.orderID)

	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "promocode.service.Rollback")
}

func (suite *PromocodeServiceTestSuite) TestRollback_DecrementUsedCountError() {
	repoErr := errors.New("repo error")
	testutils.ExpectTransaction(suite.ctx, suite.txManager)

	suite.promocodeRepo.EXPECT().GetByCodeForUpdate(suite.ctx, suite.promo.Code, repository.GetPromocodeFilter{
		IncludeDeleted: true,
	}).
		Return(&suite.promo, nil).Once()

	suite.usageRepo.EXPECT().DeleteByOrderAndPromocode(suite.ctx, suite.orderID, suite.promo.ID).
		Return(nil).Once()

	suite.promocodeRepo.EXPECT().DecrementUsedCount(suite.ctx, suite.promo.ID).
		Return(repoErr).Once()

	err := suite.service.Rollback(suite.ctx, suite.promo.Code, suite.orderID)

	suite.ErrorIs(err, repoErr)
	suite.ErrorContains(err, "promocode.service.Rollback")
}

func (suite *PromocodeServiceTestSuite) TestRollback_TransactionError() {
	txErr := errors.New("transaction error")
	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		Return(txErr).Once()

	err := suite.service.Rollback(suite.ctx, suite.promo.Code, suite.orderID)

	suite.ErrorIs(err, txErr)
	suite.ErrorContains(err, "promocode.service.Rollback")
}

// ==================== CalculateDiscount Tests ====================

func (suite *PromocodeServiceTestSuite) TestCalculateDiscount() {
	tests := []struct {
		name   string
		promo  models.Promocode
		amount int64
		want   int64
	}{
		{"fixed", models.Promocode{DiscountType: models.DiscountFixed, DiscountValue: 150}, 1000, 150},
		{"fixed ignores percentage cap", models.Promocode{DiscountType: models.DiscountFixed, DiscountValue: 150, MaxDiscount: new(int64(100))}, 1000, 150},
		{"fixed limited by minimum payable", models.Promocode{DiscountType: models.DiscountFixed, DiscountValue: 1000}, 1000, 800},
		{"order below minimum payable", models.Promocode{DiscountType: models.DiscountFixed, DiscountValue: 150}, 199, 0},
		{"order at minimum payable", models.Promocode{DiscountType: models.DiscountFixed, DiscountValue: 150}, 200, 0},
		{"order one kopeck above minimum payable", models.Promocode{DiscountType: models.DiscountFixed, DiscountValue: 150}, 201, 1},
		{"zero discount value", models.Promocode{DiscountType: models.DiscountFixed}, 1000, 0},
		{"negative discount value", models.Promocode{DiscountType: models.DiscountPercentage, DiscountValue: -1}, 1000, 0},
		{"unknown discount type", models.Promocode{DiscountType: "unknown", DiscountValue: 150}, 1000, 0},
		{"percentage rounds down", models.Promocode{DiscountType: models.DiscountPercentage, DiscountValue: 15}, 999, 149},
		{"percentage limited by cap", models.Promocode{DiscountType: models.DiscountPercentage, DiscountValue: 15, MaxDiscount: new(int64(100))}, 1000, 100},
		{"percentage below cap", models.Promocode{DiscountType: models.DiscountPercentage, DiscountValue: 15, MaxDiscount: new(int64(200))}, 1000, 150},
		{"minimum payable limits capped percentage", models.Promocode{DiscountType: models.DiscountPercentage, DiscountValue: 100, MaxDiscount: new(int64(900))}, 1000, 800},
		{"negative percentage cap yields zero", models.Promocode{DiscountType: models.DiscountPercentage, DiscountValue: 15, MaxDiscount: new(int64(-1))}, 1000, 0},
		{"percentage above 100", models.Promocode{DiscountType: models.DiscountPercentage, DiscountValue: 101}, 1000, 0},
		{"100 percent on maximum order", models.Promocode{DiscountType: models.DiscountPercentage, DiscountValue: 100}, math.MaxInt64, math.MaxInt64 - 200},
		{"uncapped percentage on maximum order", models.Promocode{DiscountType: models.DiscountPercentage, DiscountValue: 99}, math.MaxInt64, 9_131_138_316_486_228_048},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			suite.Equal(tt.want, calculateDiscount(&tt.promo, tt.amount))
		})
	}
}

// ==================== IsPromocodeUnavailable Tests ====================

func (suite *PromocodeServiceTestSuite) TestIsPromocodeUnavailable() {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"not found", apperror.ErrPromocodeNotFound, true},
		{"expired", apperror.ErrPromocodeExpired, true},
		{"usage limit exceeded", apperror.ErrPromocodeUsageLimitExceeded, true},
		{"order amount below minimum", apperror.ErrOrderAmountBelowMinimum, true},
		{"already used", apperror.ErrPromocodeAlreadyUsed, true},
		{"zero discount", apperror.ErrPromocodeNoDiscount, true},
		{"repository error", errors.New("repo error"), false},
		{"no error", nil, false},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			err := tt.err
			if err != nil {
				err = apperror.Wrap("promocode.service.ValidateAndCalculate", err)
			}

			suite.Equal(tt.want, IsPromocodeUnavailable(err))
		})
	}
}
