package service

import (
	"context"
	"errors"
	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	promocodeMocks "go-shop-backend/internal/promocode/mocks"
	"go-shop-backend/internal/repository"
	repoMocks "go-shop-backend/internal/repository/mocks"
	serviceMocks "go-shop-backend/internal/service/mocks"
	"go-shop-backend/internal/tasks"
	tasksMocks "go-shop-backend/internal/tasks/mocks"
	uploadMocks "go-shop-backend/internal/upload/mocks"
	"go-shop-backend/pkg/apperror"
	databaseMocks "go-shop-backend/pkg/database/mocks"
	paymentproviderMocks "go-shop-backend/pkg/paymentprovider/mocks"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type OrderServiceTestSuite struct {
	suite.Suite
	orderRepo        *repoMocks.MockOrderRepository
	orderItemRepo    *repoMocks.MockOrderItemRepository
	addressRepo      *repoMocks.MockAddressRepository
	txManager        *databaseMocks.MockTxManager
	paymentProvider  *paymentproviderMocks.MockProvider
	orderTask        *tasksMocks.MockOrderTask
	publicURLBuilder *uploadMocks.MockPublicURLBuilder
	inventoryService *serviceMocks.MockInventoryService
	promocodeService *promocodeMocks.MockService
	orderService     *orderService

	ctx              context.Context
	userID           uuid.UUID
	sessionID        uuid.UUID
	orderID          uuid.UUID
	productID        uuid.UUID
	itemID           uuid.UUID
	addressID        uuid.UUID
	paymentID        string
	providerName     string
	orderCancelDelay time.Duration
}

func (suite *OrderServiceTestSuite) SetupTest() {
	suite.orderCancelDelay = 10 * time.Minute

	suite.orderRepo = repoMocks.NewMockOrderRepository(suite.T())
	suite.orderItemRepo = repoMocks.NewMockOrderItemRepository(suite.T())
	suite.addressRepo = repoMocks.NewMockAddressRepository(suite.T())
	suite.txManager = databaseMocks.NewMockTxManager(suite.T())
	suite.orderTask = tasksMocks.NewMockOrderTask(suite.T())
	suite.publicURLBuilder = uploadMocks.NewMockPublicURLBuilder(suite.T())
	suite.inventoryService = serviceMocks.NewMockInventoryService(suite.T())
	suite.promocodeService = promocodeMocks.NewMockService(suite.T())
	suite.orderService = NewOrderService(
		suite.orderRepo,
		suite.orderItemRepo,
		suite.addressRepo,
		suite.orderTask,
		suite.txManager,
		suite.orderCancelDelay,
		suite.publicURLBuilder,
		suite.inventoryService,
		suite.promocodeService,
	)

	suite.ctx = context.Background()
	suite.userID = uuid.New()
	suite.sessionID = uuid.New()
	suite.orderID = uuid.New()
	suite.productID = uuid.New()
	suite.itemID = uuid.New()
	suite.addressID = uuid.New()
	suite.paymentID = uuid.NewString()
	suite.providerName = "test provider"
}

func TestOrderServiceTestSuite(t *testing.T) {
	suite.Run(t, new(OrderServiceTestSuite))
}

// ==================== CreateOrder Tests ====================

func (suite *OrderServiceTestSuite) TestCreateOrder_Success() {
	order := &models.Order{
		UserID:    &suite.userID,
		SessionID: suite.sessionID,
		Status:    models.OrderStatusDraft,
	}

	suite.orderRepo.EXPECT().Create(suite.ctx, order).
		Return(nil).Once()

	response, err := suite.orderService.CreateOrder(suite.ctx, &suite.userID, suite.sessionID)

	suite.NotNil(response)
	suite.NoError(err)
	suite.Equal(order.ID, response.ID)
	suite.Equal(models.OrderStatusDraft, models.OrderStatus(response.Status))
}

func (suite *OrderServiceTestSuite) TestCreateOrder_WithNilUserID() {
	order := &models.Order{
		UserID:    nil,
		SessionID: suite.sessionID,
		Status:    models.OrderStatusDraft,
	}

	suite.orderRepo.EXPECT().Create(suite.ctx, order).
		Return(nil).Once()

	response, err := suite.orderService.CreateOrder(suite.ctx, nil, suite.sessionID)

	suite.NotNil(response)
	suite.NoError(err)
	suite.Equal(order.ID, response.ID)
	suite.Equal(models.OrderStatusDraft, models.OrderStatus(response.Status))
}

func (suite *OrderServiceTestSuite) TestCreateOrder_RepositoryError() {
	dbError := errors.New("db error")
	suite.orderRepo.EXPECT().Create(suite.ctx, mock.AnythingOfType("*models.Order")).
		Return(dbError).Once()

	response, err := suite.orderService.CreateOrder(suite.ctx, &suite.userID, suite.sessionID)

	suite.Nil(response)
	suite.ErrorIs(err, dbError)
	suite.ErrorContains(err, "orderService.CreateOrder")
}

// ==================== GetOrder Tests ====================

func (suite *OrderServiceTestSuite) TestGetOrder_Success() {
	order := &models.Order{
		ID: suite.orderID,
		Items: []models.OrderItem{
			{
				ID: suite.itemID,
				Product: models.Product{
					ID: suite.productID,
					Uploads: []*models.Upload{
						{
							ObjectKey: "key1",
						},
						{
							ObjectKey: "key2",
						},
					},
				},
			},
		},
	}

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	suite.publicURLBuilder.EXPECT().PublicURL(mock.AnythingOfType("string")).
		Return("key").Times(2)

	response, err := suite.orderService.GetOrder(suite.ctx, &suite.userID, suite.sessionID, suite.orderID)

	suite.NotNil(response)
	suite.NoError(err)
	suite.Equal(order.ID, response.ID)
}

func (suite *OrderServiceTestSuite) TestGetOrder_NotFound() {
	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.orderService.GetOrder(suite.ctx, &suite.userID, suite.sessionID, suite.orderID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "orderService.GetOrder")
}

func (suite *OrderServiceTestSuite) TestGetOrder_RepositoryError() {
	dbError := errors.New("db error")
	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(nil, dbError).Once()

	response, err := suite.orderService.GetOrder(suite.ctx, &suite.userID, suite.sessionID, suite.orderID)

	suite.Nil(response)
	suite.ErrorIs(err, dbError)
	suite.ErrorContains(err, "orderService.GetOrder")
}

// ==================== GetOrders Tests ====================

func (suite *OrderServiceTestSuite) TestGetOrders_Success() {
	orders := []*models.Order{
		{
			ID:        suite.orderID,
			UserID:    &suite.userID,
			SessionID: suite.sessionID,
			Status:    models.OrderStatusCanceled,
			Items: []models.OrderItem{
				{
					ID: suite.itemID,
					Product: models.Product{
						ID: suite.productID,
						Uploads: []*models.Upload{
							{
								ObjectKey: "key",
							},
						},
					},
				},
			},
		},
		{
			ID:        uuid.New(),
			UserID:    &suite.userID,
			SessionID: suite.sessionID,
			Status:    models.OrderStatusCanceled,
		},
	}
	req := dto.ListOrderRequest{
		Limit:  10,
		Offset: 0,
		Status: string(models.OrderStatusCanceled),
	}

	filter := repository.ListOrderFilter{
		Limit:  req.Limit,
		Offset: req.Offset,
		Status: req.Status,
	}

	suite.orderRepo.EXPECT().GetListByOwner(suite.ctx, &suite.userID, suite.sessionID, filter).
		Return(orders, int64(5), nil).Once()

	suite.publicURLBuilder.EXPECT().PublicURL(mock.AnythingOfType("string")).
		Return("key").Once()

	response, total, err := suite.orderService.GetOrders(suite.ctx, &suite.userID, suite.sessionID, req)

	suite.NotNil(response)
	suite.NoError(err)
	suite.Equal(int64(5), total)
	suite.Len(response, 2)
	suite.Len(response[0].Items, 1)
	suite.Len(response[1].Items, 0)
}

func (suite *OrderServiceTestSuite) TestGetOrders_Empty() {
	req := dto.ListOrderRequest{Limit: 10, Offset: 0}
	filter := repository.ListOrderFilter{Limit: req.Limit, Offset: req.Offset}

	suite.orderRepo.EXPECT().GetListByOwner(suite.ctx, &suite.userID, suite.sessionID, filter).
		Return([]*models.Order{}, int64(0), nil).Once()

	response, total, err := suite.orderService.GetOrders(suite.ctx, &suite.userID, suite.sessionID, req)

	suite.NoError(err)
	suite.Empty(response)
	suite.Equal(int64(0), total)
}

func (suite *OrderServiceTestSuite) TestGetOrders_RepositoryError() {
	req := dto.ListOrderRequest{}
	filter := repository.ListOrderFilter{}

	dbError := errors.New("db error")
	suite.orderRepo.EXPECT().GetListByOwner(suite.ctx, &suite.userID, suite.sessionID, filter).
		Return(nil, int64(0), dbError).Once()

	response, total, err := suite.orderService.GetOrders(suite.ctx, &suite.userID, suite.sessionID, req)

	suite.Nil(response)
	suite.ErrorIs(err, dbError)
	suite.ErrorContains(err, "orderService.GetOrders")
	suite.Equal(int64(0), total)
}

// ==================== AddItem Tests ====================

func (suite *OrderServiceTestSuite) TestAddItem_Success() {
	product := &models.Product{
		ID:       suite.productID,
		Name:     "Test Product",
		Price:    1000,
		Stock:    10,
		Reserved: 0,
		IsActive: true,
	}

	orderTotalAmount := int64(2_000)
	promo := &models.Promocode{Code: "WELCOME10"}
	discount := int64(200)

	req := dto.AddOrderItemRequest{
		ProductID: suite.productID,
		Quantity:  2,
	}

	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 1_000,
		Promocode:   &promo.Code,
		Discount:    100,
		Items: []models.OrderItem{
			{
				ID:          suite.itemID,
				OrderID:     suite.orderID,
				ProductID:   suite.productID,
				ProductName: "Test Product",
				Quantity:    2,
				UnitPrice:   1000,
				Product: models.Product{
					ID: suite.productID,
					Uploads: []*models.Upload{
						{
							ObjectKey: "test1.png",
						},
						{
							ObjectKey: "test2.jpg",
						},
					},
				},
			},
		},
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(order, nil).Once()

	suite.inventoryService.EXPECT().CheckProduct(suite.ctx, suite.productID, req.Quantity).
		Return(product, nil).Once()

	suite.orderItemRepo.EXPECT().Upsert(suite.ctx, mock.AnythingOfType("*models.OrderItem")).
		Return(nil).Once()

	suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
		Return(order, nil).Once()

	suite.promocodeService.EXPECT().ValidateAndCalculate(suite.ctx, suite.userID, promo.Code, orderTotalAmount).
		Return(promo, discount, nil).Once()

	suite.orderRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(o *models.Order) bool {
		return o.TotalAmount == orderTotalAmount && o.Discount == discount &&
			o.Promocode != nil && *o.Promocode == promo.Code
	})).
		Return(nil).Once()

	suite.publicURLBuilder.EXPECT().PublicURL(mock.AnythingOfType("string")).
		Return("key").Times(2)

	response, err := suite.orderService.AddItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, req)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(suite.orderID, response.ID)
	suite.Len(response.Items, 1)
	suite.Equal(response.Items[0].ProductID, suite.productID)
	suite.Equal(orderTotalAmount, response.TotalAmount)
	suite.Equal(&promo.Code, response.Promocode)
	suite.Equal(discount, response.Discount)
	suite.Equal(int64(1_800), response.FinalAmount)
	suite.Len(response.Items[0].Product.Uploads, 2)
	suite.NotEmpty(response.Items[0].Product.Uploads[0].URL)
	suite.NotEmpty(response.Items[0].Product.Uploads[1].URL)
}

func (suite *OrderServiceTestSuite) TestAddItem_InvalidQuantity() {
	tests := []struct {
		name string
		req  dto.AddOrderItemRequest
		err  error
	}{
		{
			name: "zero quantity",
			req: dto.AddOrderItemRequest{
				ProductID: suite.productID,
				Quantity:  0,
			},
			err: apperror.ErrInvalidQuantity,
		},
		{
			name: "negative quantity",
			req: dto.AddOrderItemRequest{
				ProductID: suite.productID,
				Quantity:  -10,
			},
			err: apperror.ErrInvalidQuantity,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			response, err := suite.orderService.AddItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, tt.req)

			suite.Nil(response)
			suite.ErrorIs(err, tt.err)
			suite.ErrorContains(err, "orderService.AddItem")
		})
	}
}

func (suite *OrderServiceTestSuite) TestAddItem_OrderNotFound() {
	req := dto.AddOrderItemRequest{
		ProductID: suite.productID,
		Quantity:  2,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.orderService.AddItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "orderService.AddItem")
}

func (suite *OrderServiceTestSuite) TestAddItem_InvalidOrderStatus() {
	tests := []struct {
		name   string
		status models.OrderStatus
	}{
		{
			name:   "status pending",
			status: models.OrderStatusPending,
		},
		{
			name:   "status paid",
			status: models.OrderStatusPaid,
		},
		{
			name:   "status canceled",
			status: models.OrderStatusCanceled,
		},
		{
			name:   "status completed",
			status: models.OrderStatusCompleted,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			order := &models.Order{
				ID:        suite.orderID,
				UserID:    &suite.userID,
				SessionID: suite.sessionID,
				Status:    tt.status,
			}

			req := dto.AddOrderItemRequest{
				ProductID: suite.productID,
				Quantity:  2,
			}

			suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
				RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Once()

			suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
				Return(order, nil).Once()

			response, err := suite.orderService.AddItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, req)

			suite.Nil(response)
			suite.ErrorIs(err, apperror.ErrInvalidOrderStatus)
			suite.ErrorContains(err, "orderService.AddItem")
		})
	}
}

func (suite *OrderServiceTestSuite) TestAddItem_InsufficientStock() {
	order := &models.Order{
		ID:        suite.orderID,
		UserID:    &suite.userID,
		SessionID: suite.sessionID,
		Status:    models.OrderStatusDraft,
	}

	req := dto.AddOrderItemRequest{
		ProductID: suite.productID,
		Quantity:  10,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(order, nil).Once()

	suite.inventoryService.EXPECT().CheckProduct(suite.ctx, suite.productID, req.Quantity).
		Return(nil, apperror.ErrInsufficientStock).Once()

	response, err := suite.orderService.AddItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrInsufficientStock)
	suite.ErrorContains(err, "orderService.AddItem")
}

func (suite *OrderServiceTestSuite) TestAddItem_RepositoryError() {
	dbError := errors.New("db error")
	req := dto.AddOrderItemRequest{
		ProductID: suite.productID,
		Quantity:  2,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(nil, dbError).Once()

	response, err := suite.orderService.AddItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, req)

	suite.Nil(response)
	suite.ErrorIs(err, dbError)
	suite.ErrorContains(err, "orderService.AddItem")
}

// ==================== RemoveItem Tests ====================

func (suite *OrderServiceTestSuite) TestRemoveItem_Success() {
	orderTotalAmount := int64(13_500)

	order := &models.Order{
		ID:        suite.orderID,
		UserID:    &suite.userID,
		SessionID: suite.sessionID,
		Status:    models.OrderStatusDraft,
		Items: []models.OrderItem{
			{
				ID:        suite.itemID,
				Quantity:  2,
				UnitPrice: 2500,
			},
			{
				ID:        uuid.New(),
				Quantity:  3,
				UnitPrice: 4500,
				Product: models.Product{
					Uploads: []*models.Upload{
						{
							ObjectKey: "test.png",
						},
					},
				},
			},
		},
	}

	orderAfterDelete := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 18_500,
		Promocode:   new("MINIMUM"),
		Discount:    1_000,
		Items:       []models.OrderItem{order.Items[1]},
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(order, nil).Once()

	suite.orderItemRepo.EXPECT().RemoveItem(suite.ctx, suite.orderID, suite.itemID).
		Return(nil).Once()

	suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
		Return(orderAfterDelete, nil).Once()

	suite.promocodeService.EXPECT().ValidateAndCalculate(suite.ctx, suite.userID, "MINIMUM", orderTotalAmount).
		Return(nil, 0, apperror.ErrOrderAmountBelowMinimum).Once()

	suite.orderRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(o *models.Order) bool {
		return o.TotalAmount == orderTotalAmount && o.Discount == 0 && o.Promocode == nil
	})).
		Return(nil).Once()

	suite.publicURLBuilder.EXPECT().PublicURL(mock.AnythingOfType("string")).
		Return("key").Once()

	response, err := suite.orderService.RemoveItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, suite.itemID)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(orderTotalAmount, response.TotalAmount)
	suite.Equal(orderTotalAmount, response.FinalAmount)
	suite.Nil(response.Promocode)
}

func (suite *OrderServiceTestSuite) TestRemoveItem_OrderNotFound() {
	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.orderService.RemoveItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, suite.itemID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "orderService.RemoveItem")
}

func (suite *OrderServiceTestSuite) TestRemoveItem_InvalidOrderStatus() {
	tests := []struct {
		name   string
		status models.OrderStatus
	}{
		{
			name:   "status pending",
			status: models.OrderStatusPending,
		},
		{
			name:   "status paid",
			status: models.OrderStatusPaid,
		},
		{
			name:   "status canceled",
			status: models.OrderStatusCanceled,
		},
		{
			name:   "status completed",
			status: models.OrderStatusCompleted,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			order := &models.Order{
				ID:        suite.orderID,
				UserID:    &suite.userID,
				SessionID: suite.sessionID,
				Status:    tt.status,
			}

			suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
				RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Once()

			suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
				Return(order, nil).Once()

			response, err := suite.orderService.RemoveItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, suite.itemID)

			suite.Nil(response)
			suite.ErrorIs(err, apperror.ErrInvalidOrderStatus)
			suite.ErrorContains(err, "orderService.RemoveItem")
		})
	}
}

func (suite *OrderServiceTestSuite) TestRemoveItem_ItemNotFound() {
	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 2000,
		Items: []models.OrderItem{
			{
				ID:        uuid.New(),
				ProductID: suite.productID,
				UnitPrice: 1000,
				Quantity:  2,
			},
		},
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(order, nil).Once()

	suite.orderItemRepo.EXPECT().RemoveItem(suite.ctx, suite.orderID, suite.itemID).
		Return(repository.ErrRecordNotFound).Once()

	response, err := suite.orderService.RemoveItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, suite.itemID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrItemNotFound)
	suite.ErrorContains(err, "orderService.RemoveItem")
}

func (suite *OrderServiceTestSuite) TestRemoveItem_RepositoryError() {
	dbError := errors.New("db error")

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(nil, dbError).Once()

	response, err := suite.orderService.RemoveItem(suite.ctx, &suite.userID, suite.sessionID, suite.orderID, suite.itemID)

	suite.Nil(response)
	suite.ErrorIs(err, dbError)
	suite.ErrorContains(err, "orderService.RemoveItem")
}

// ==================== Clear Tests ====================

func (suite *OrderServiceTestSuite) TestClear_Success() {
	orderTotalAmount := int64(0)
	promoCode := "WELCOME10"

	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 2000,
		Promocode:   &promoCode,
		Discount:    200,
		Items: []models.OrderItem{
			{ID: suite.itemID, Quantity: 2, UnitPrice: 1000},
		},
	}

	clearedOrder := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: order.TotalAmount,
		Promocode:   order.Promocode,
		Discount:    order.Discount,
		Items:       []models.OrderItem{},
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(order, nil).Once()

	suite.orderItemRepo.EXPECT().Clear(suite.ctx, suite.orderID).
		Return(nil).Once()

	suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
		Return(clearedOrder, nil).Once()

	suite.orderRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(o *models.Order) bool {
		return o.TotalAmount == orderTotalAmount && o.Discount == 0 && o.Promocode == nil
	})).
		Return(nil).Once()

	response, err := suite.orderService.Clear(suite.ctx, &suite.userID, suite.sessionID, suite.orderID)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(orderTotalAmount, response.TotalAmount)
	suite.Equal(int64(0), response.Discount)
	suite.Equal(int64(0), response.FinalAmount)
	suite.Nil(response.Promocode)
	suite.Len(response.Items, 0)
}

func (suite *OrderServiceTestSuite) TestClear_OrderNotFound() {
	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.orderService.Clear(suite.ctx, &suite.userID, suite.sessionID, suite.orderID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "orderService.Clear")
}

func (suite *OrderServiceTestSuite) TestClear_InvalidOrderStatus() {
	tests := []struct {
		name   string
		status models.OrderStatus
	}{
		{
			name:   "status pending",
			status: models.OrderStatusPending,
		},
		{
			name:   "status paid",
			status: models.OrderStatusPaid,
		},
		{
			name:   "status canceled",
			status: models.OrderStatusCanceled,
		},
		{
			name:   "status completed",
			status: models.OrderStatusCompleted,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			order := &models.Order{
				ID:        suite.orderID,
				UserID:    &suite.userID,
				SessionID: suite.sessionID,
				Status:    tt.status,
			}

			suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
				RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Once()

			suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
				Return(order, nil).Once()

			response, err := suite.orderService.Clear(suite.ctx, &suite.userID, suite.sessionID, suite.orderID)

			suite.Nil(response)
			suite.ErrorIs(err, apperror.ErrInvalidOrderStatus)
			suite.ErrorContains(err, "orderService.Clear")
		})
	}
}

func (suite *OrderServiceTestSuite) TestClear_RepositoryError() {
	order := &models.Order{
		ID:        suite.orderID,
		UserID:    &suite.userID,
		SessionID: suite.sessionID,
		Status:    models.OrderStatusDraft,
	}

	dbError := errors.New("database error")

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, false).
		Return(order, nil).Once()

	suite.orderItemRepo.EXPECT().Clear(suite.ctx, suite.orderID).
		Return(dbError).Once()

	response, err := suite.orderService.Clear(suite.ctx, &suite.userID, suite.sessionID, suite.orderID)

	suite.Nil(response)
	suite.ErrorIs(err, dbError)
	suite.ErrorContains(err, "orderService.Clear")
}

// ==================== ApplyPromocode Tests ====================

func (suite *OrderServiceTestSuite) TestApplyPromocode_Success() {
	order := &models.Order{
		ID:        suite.orderID,
		UserID:    &suite.userID,
		SessionID: suite.sessionID,
		Status:    models.OrderStatusDraft,
		Items: []models.OrderItem{
			{Quantity: 2, UnitPrice: 1000},
		},
	}

	promo := &models.Promocode{
		Code: "WELCOME10",
	}

	req := dto.ApplyPromocodeRequest{
		Code: "welcome10",
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	suite.promocodeService.EXPECT().ValidateAndCalculate(suite.ctx, suite.userID, req.Code, int64(2000)).
		Return(promo, 200, nil).Once()

	suite.orderRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(o *models.Order) bool {
		return o.ID == suite.orderID &&
			o.Promocode != nil &&
			*o.Promocode == promo.Code &&
			o.TotalAmount == 2000 &&
			o.Discount == 200
	})).Return(nil).Once()

	response, err := suite.orderService.ApplyPromocode(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

	suite.NoError(err)
	suite.NotNil(response)
	suite.NotNil(response.Promocode)

	suite.Equal(promo.Code, *response.Promocode)
	suite.Equal(int64(2000), response.TotalAmount)
	suite.Equal(int64(200), response.Discount)
	suite.Equal(int64(1800), response.FinalAmount)
}

func (suite *OrderServiceTestSuite) TestApplyPromocode_OrderNotFound() {
	req := dto.ApplyPromocodeRequest{
		Code: "welcome10",
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.orderService.ApplyPromocode(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "orderService.ApplyPromocode")
}

func (suite *OrderServiceTestSuite) TestApplyPromocode_Expired() {
	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		Promocode:   new("WELCOME10"),
		TotalAmount: 2_000,
		Discount:    200,
		Items:       []models.OrderItem{{Quantity: 2, UnitPrice: 1_000}},
	}
	req := dto.ApplyPromocodeRequest{Code: "EXPIRED"}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	suite.promocodeService.EXPECT().ValidateAndCalculate(suite.ctx, suite.userID, req.Code, int64(2_000)).
		Return(nil, 0, apperror.ErrPromocodeExpired).Once()

	response, err := suite.orderService.ApplyPromocode(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrPromocodeExpired)
	suite.ErrorContains(err, "orderService.ApplyPromocode")
}

func (suite *OrderServiceTestSuite) TestApplyPromocode_InvalidOrderStatus() {
	tests := []struct {
		name   string
		status models.OrderStatus
	}{
		{
			name:   "status pending",
			status: models.OrderStatusPending,
		},
		{
			name:   "status paid",
			status: models.OrderStatusPaid,
		},
		{
			name:   "status canceled",
			status: models.OrderStatusCanceled,
		},
		{
			name:   "status completed",
			status: models.OrderStatusCompleted,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			order := &models.Order{
				ID:        suite.orderID,
				UserID:    &suite.userID,
				SessionID: suite.sessionID,
				Status:    tt.status,
			}

			req := dto.ApplyPromocodeRequest{
				Code: "welcome10",
			}

			suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
				RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Once()

			suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
				Return(order, nil).Once()

			response, err := suite.orderService.ApplyPromocode(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

			suite.Nil(response)
			suite.ErrorIs(err, apperror.ErrInvalidOrderStatus)
			suite.ErrorContains(err, "orderService.ApplyPromocode")
		})
	}
}

// ==================== RemovePromocode Tests ====================

func (suite *OrderServiceTestSuite) TestRemovePromocode_Success() {
	promoCode := "WELCOME10"

	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		Promocode:   &promoCode,
		TotalAmount: 3000,
		Discount:    300,
		Items: []models.OrderItem{
			{Quantity: 2, UnitPrice: 1000},
		},
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	suite.orderRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(o *models.Order) bool {
		return o.ID == suite.orderID &&
			o.Promocode == nil &&
			o.TotalAmount == 2000 &&
			o.Discount == 0
	})).Return(nil).Once()

	response, err := suite.orderService.RemovePromocode(suite.ctx, suite.userID, suite.sessionID, suite.orderID)

	suite.NoError(err)
	suite.NotNil(response)

	suite.Nil(response.Promocode)
	suite.Equal(int64(2000), response.TotalAmount)
	suite.Equal(int64(0), response.Discount)
	suite.Equal(int64(2000), response.FinalAmount)
}

func (suite *OrderServiceTestSuite) TestRemovePromocode_OrderNotFound() {
	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.orderService.RemovePromocode(suite.ctx, suite.userID, suite.sessionID, suite.orderID)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "orderService.RemovePromocode")
}

func (suite *OrderServiceTestSuite) TestRemovePromocode_InvalidOrderStatus() {
	tests := []struct {
		name   string
		status models.OrderStatus
	}{
		{
			name:   "status pending",
			status: models.OrderStatusPending,
		},
		{
			name:   "status paid",
			status: models.OrderStatusPaid,
		},
		{
			name:   "status canceled",
			status: models.OrderStatusCanceled,
		},
		{
			name:   "status completed",
			status: models.OrderStatusCompleted,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			promoCode := "WELCOME10"

			order := &models.Order{
				ID:        suite.orderID,
				UserID:    &suite.userID,
				SessionID: suite.sessionID,
				Status:    tt.status,
				Promocode: &promoCode,
				Discount:  200,
			}

			suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
				RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Once()

			suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
				Return(order, nil).Once()

			response, err := suite.orderService.RemovePromocode(suite.ctx, suite.userID, suite.sessionID, suite.orderID)

			suite.Nil(response)
			suite.ErrorIs(err, apperror.ErrInvalidOrderStatus)
			suite.ErrorContains(err, "orderService.RemovePromocode")
		})
	}
}

// ==================== Checkout Tests ====================

func (suite *OrderServiceTestSuite) TestCheckout_Success() {
	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 13_000,
		Promocode:   new("WELCOME10"),
		Discount:    1_300,
		Items: []models.OrderItem{
			{
				ID:        suite.itemID,
				ProductID: suite.productID,
				UnitPrice: 2000,
				Quantity:  5,
			},
			{
				ID:        uuid.New(),
				ProductID: uuid.New(),
				UnitPrice: 1000,
				Quantity:  2,
			},
		},
	}

	address := &models.Address{
		ID: suite.addressID,
	}

	req := dto.OrderCheckoutRequest{
		AddressID: suite.addressID,
	}

	payload := tasks.CancelOrderPayload{
		OrderID: suite.orderID,
		UserID:  suite.userID,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
		Return(address, nil).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	suite.promocodeService.EXPECT().Apply(suite.ctx, suite.orderID, suite.userID, "WELCOME10", int64(12_000)).
		Return(1_200, nil).Once()

	suite.inventoryService.EXPECT().ReserveItems(suite.ctx, mock.Anything).
		Return(nil).Once()

	suite.orderRepo.EXPECT().Update(suite.ctx, mock.AnythingOfType("*models.Order")).
		Run(func(ctx context.Context, o *models.Order) {
			suite.Equal(suite.userID, *o.UserID)
			suite.Equal(int64(12_000), o.TotalAmount)
			suite.Equal(new("WELCOME10"), o.Promocode)
			suite.Equal(int64(1_200), o.Discount)
			suite.Equal(models.OrderStatusPending, o.Status)
			suite.Nil(o.PaymentID)
			suite.Nil(o.ProviderName)
			suite.NotNil(o.ExpiresAt)
			suite.NotNil(o.Address)
		}).Return(nil).Once()

	suite.orderTask.EXPECT().EnqueueCancelOrder(suite.ctx, payload, suite.orderCancelDelay).
		Return(nil).Once()

	response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

	suite.NoError(err)
	suite.NotNil(response)
	suite.Equal(suite.orderID, response.ID)
	suite.Equal(new("WELCOME10"), response.Promocode)
	suite.Equal(int64(12_000), response.TotalAmount)
	suite.Equal(int64(1_200), response.Discount)
	suite.Equal(int64(10_800), response.FinalAmount)
}

func (suite *OrderServiceTestSuite) TestCheckout_UnavailablePromocode() {
	orderTotalAmount := int64(2_000)
	promoCode := "WELCOME10"
	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 3_000,
		Promocode:   &promoCode,
		Discount:    300,
		Items: []models.OrderItem{
			{ProductID: suite.productID, Quantity: 2, UnitPrice: 1_000},
		},
	}
	req := dto.OrderCheckoutRequest{AddressID: suite.addressID}
	payload := tasks.CancelOrderPayload{OrderID: suite.orderID, UserID: suite.userID}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
		Return(&models.Address{ID: suite.addressID}, nil).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	suite.promocodeService.EXPECT().Apply(suite.ctx, suite.orderID, suite.userID, promoCode, orderTotalAmount).
		Return(0, apperror.ErrPromocodeUsageLimitExceeded).Once()

	suite.inventoryService.EXPECT().ReserveItems(suite.ctx, mock.Anything).
		Return(nil).Once()

	suite.orderRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(o *models.Order) bool {
		return o.Status == models.OrderStatusPending && o.TotalAmount == orderTotalAmount &&
			o.Promocode == nil && o.Discount == 0
	})).Return(nil).Once()

	suite.orderTask.EXPECT().EnqueueCancelOrder(suite.ctx, payload, suite.orderCancelDelay).
		Return(nil).Once()

	response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

	suite.Require().NoError(err)
	suite.Require().NotNil(response)
	suite.Nil(response.Promocode)
	suite.Equal(int64(0), response.Discount)
	suite.Equal(orderTotalAmount, response.TotalAmount)
	suite.Equal(orderTotalAmount, response.FinalAmount)
}

func (suite *OrderServiceTestSuite) TestCheckout_PromocodeApplyError() {
	promoCode := "WELCOME10"
	order := &models.Order{
		ID:        suite.orderID,
		UserID:    &suite.userID,
		SessionID: suite.sessionID,
		Status:    models.OrderStatusDraft,
		Promocode: &promoCode,
		Items: []models.OrderItem{
			{ProductID: suite.productID, Quantity: 2, UnitPrice: 1_000},
		},
	}
	req := dto.OrderCheckoutRequest{AddressID: suite.addressID}
	dbError := errors.New("db error")

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
		Return(&models.Address{ID: suite.addressID}, nil).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	suite.promocodeService.EXPECT().Apply(suite.ctx, suite.orderID, suite.userID, promoCode, int64(2_000)).
		Return(0, dbError).Once()

	response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

	suite.Nil(response)
	suite.ErrorIs(err, dbError)
	suite.ErrorContains(err, "orderService.Checkout")
}

func (suite *OrderServiceTestSuite) TestCheckout_LinkUser() {
	order := &models.Order{
		ID:          suite.orderID,
		UserID:      nil,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 4000,
		Items: []models.OrderItem{
			{
				ID:        suite.itemID,
				ProductID: suite.productID,
				UnitPrice: 1000,
				Quantity:  4,
			},
		},
	}

	address := &models.Address{
		ID: suite.addressID,
	}

	req := dto.OrderCheckoutRequest{
		AddressID: suite.addressID,
	}

	payload := tasks.CancelOrderPayload{
		OrderID: suite.orderID,
		UserID:  suite.userID,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
		Return(address, nil).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	suite.inventoryService.EXPECT().ReserveItems(suite.ctx, mock.Anything).
		Return(nil).Once()

	suite.orderRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(o *models.Order) bool {
		return o.UserID != nil && *o.UserID == suite.userID
	})).Return(nil).Once()

	suite.orderTask.EXPECT().EnqueueCancelOrder(suite.ctx, payload, suite.orderCancelDelay).
		Return(nil).Once()

	response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

	suite.NoError(err)
	suite.NotNil(response)

	suite.NotNil(order.UserID)
	suite.Equal(suite.userID, *order.UserID)
	suite.Equal(suite.orderID, response.ID)
}

func (suite *OrderServiceTestSuite) TestCheckout_AddressNotFound() {
	req := dto.OrderCheckoutRequest{
		AddressID: suite.addressID,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrAddressNotFound)
	suite.ErrorContains(err, "orderService.Checkout")
}

func (suite *OrderServiceTestSuite) TestCheckout_InvalidOrderStatus() {
	tests := []struct {
		name   string
		status models.OrderStatus
	}{
		{
			name:   "status pending",
			status: models.OrderStatusPending,
		},
		{
			name:   "status paid",
			status: models.OrderStatusPaid,
		},
		{
			name:   "status canceled",
			status: models.OrderStatusCanceled,
		},
		{
			name:   "status completed",
			status: models.OrderStatusCompleted,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			order := &models.Order{
				ID:          suite.orderID,
				UserID:      &suite.userID,
				SessionID:   suite.sessionID,
				Status:      tt.status,
				TotalAmount: 4000,
				Items: []models.OrderItem{
					{
						ID:        suite.itemID,
						ProductID: suite.productID,
						UnitPrice: 1000,
						Quantity:  4,
					},
				},
			}

			address := &models.Address{
				ID: suite.addressID,
			}

			req := dto.OrderCheckoutRequest{
				AddressID: suite.addressID,
			}

			suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
				RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Once()

			suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
				Return(address, nil).Once()

			suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
				Return(order, nil).Once()

			response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, order.ID, req)

			suite.Nil(response)
			suite.ErrorIs(err, apperror.ErrInvalidOrderStatus)
			suite.ErrorContains(err, "orderService.Checkout")
		})
	}

}

func (suite *OrderServiceTestSuite) TestCheckout_EmptyOrder() {
	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 4000,
	}

	address := &models.Address{
		ID: suite.addressID,
	}

	req := dto.OrderCheckoutRequest{
		AddressID: suite.addressID,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
		Return(address, nil).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, order.ID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrEmptyOrder)
	suite.ErrorContains(err, "orderService.Checkout")
}

func (suite *OrderServiceTestSuite) TestCheckout_UnavailableItemError() {
	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 4000,
		Items: []models.OrderItem{
			{
				ID:        suite.itemID,
				ProductID: suite.productID,
				UnitPrice: 1000,
				Quantity:  10,
			},
		},
	}

	unavailableItems := []apperror.UnavailableItem{
		{
			ID:           suite.itemID,
			ProductID:    suite.productID,
			RequestedQty: 10,
			AvailableQty: 5,
			Action:       "reserve",
			Reason:       apperror.ErrInsufficientStock.Error(),
		},
	}

	address := &models.Address{
		ID: suite.addressID,
	}

	req := dto.OrderCheckoutRequest{
		AddressID: suite.addressID,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
		Return(address, nil).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(order, nil).Once()

	suite.inventoryService.EXPECT().ReserveItems(suite.ctx, mock.Anything).
		Return(apperror.UnavailableItemsError(unavailableItems)).Once()

	response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, order.ID, req)

	suite.Nil(response)

	items, ok := apperror.GetUnavailableItemsFromError(err)
	suite.True(ok)
	suite.Len(items, 1)
	suite.Equal(suite.itemID, items[0].ID)
	suite.Equal(suite.productID, items[0].ProductID)
	suite.Equal(10, items[0].RequestedQty)
	suite.Equal(5, items[0].AvailableQty)
	suite.Equal("reserve", items[0].Action)
	suite.Equal(apperror.ErrInsufficientStock.Error(), items[0].Reason)
	suite.ErrorContains(err, "orderService.Checkout")
}

func (suite *OrderServiceTestSuite) TestCheckout_Forbidden() {
	address := &models.Address{
		ID: suite.addressID,
	}

	req := dto.OrderCheckoutRequest{
		AddressID: suite.addressID,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
		Return(address, nil).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(nil, repository.ErrRecordNotFound).Once()

	response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, suite.orderID, req)

	suite.Nil(response)
	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "orderService.Checkout")
}

func (suite *OrderServiceTestSuite) TestCheckout_InternalError() {
	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusDraft,
		TotalAmount: 4000,
		Items: []models.OrderItem{
			{
				ID:        suite.itemID,
				ProductID: suite.productID,
				UnitPrice: 1000,
				Quantity:  10,
			},
		},
	}

	address := &models.Address{
		ID: suite.addressID,
	}

	req := dto.OrderCheckoutRequest{
		AddressID: suite.addressID,
	}

	dbError := errors.New("db error")

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.addressRepo.EXPECT().GetByUser(suite.ctx, suite.addressID, suite.userID).
		Return(address, nil).Once()

	suite.orderRepo.EXPECT().GetByOwner(suite.ctx, suite.orderID, &suite.userID, suite.sessionID, true).
		Return(nil, dbError).Once()

	response, err := suite.orderService.Checkout(suite.ctx, suite.userID, suite.sessionID, order.ID, req)

	suite.Nil(response)
	suite.ErrorIs(err, dbError)
	suite.ErrorContains(err, "orderService.Checkout")
}

// ==================== CancelOrder Tests ====================

func (suite *OrderServiceTestSuite) TestCancelOrder_Success() {
	order := &models.Order{
		ID:          suite.orderID,
		UserID:      &suite.userID,
		SessionID:   suite.sessionID,
		Status:      models.OrderStatusPending,
		TotalAmount: 2500,
		Promocode:   new("WELCOME10"),
		Discount:    250,
		Items: []models.OrderItem{
			{ProductID: uuid.New(), Quantity: 5, UnitPrice: 1000},
			{ProductID: uuid.New(), Quantity: 1, UnitPrice: 500},
		},
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
		Return(order, nil).Once()

	suite.promocodeService.EXPECT().Rollback(suite.ctx, *order.Promocode, suite.orderID).
		Return(nil).Once()

	suite.inventoryService.EXPECT().ReleaseItems(suite.ctx, mock.Anything).
		Return(nil).Once()

	suite.orderRepo.EXPECT().Update(suite.ctx, order).
		Return(nil).Once()

	err := suite.orderService.CancelOrder(suite.ctx, suite.userID, suite.orderID)

	suite.NoError(err)
	suite.Equal(models.OrderStatusCanceled, order.Status)
	suite.Equal("WELCOME10", *order.Promocode)
	suite.Equal(int64(250), order.Discount)
}

func (suite *OrderServiceTestSuite) TestCancelOrder_OrderNotFound() {
	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
		Return(nil, repository.ErrRecordNotFound).Once()

	err := suite.orderService.CancelOrder(suite.ctx, suite.userID, suite.orderID)

	suite.ErrorIs(err, apperror.ErrOrderNotFound)
	suite.ErrorContains(err, "orderService.CancelOrder")
}

func (suite *OrderServiceTestSuite) TestCancelOrder_PromocodeRollbackError() {
	promoCode := "WELCOME10"
	order := &models.Order{
		ID:        suite.orderID,
		UserID:    &suite.userID,
		Status:    models.OrderStatusPending,
		Promocode: &promoCode,
	}
	expectedErr := errors.New("rollback promocode error")

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
		Return(order, nil).Once()

	suite.promocodeService.EXPECT().Rollback(suite.ctx, promoCode, suite.orderID).
		Return(expectedErr).Once()

	err := suite.orderService.CancelOrder(suite.ctx, suite.userID, suite.orderID)

	suite.ErrorIs(err, expectedErr)
	suite.ErrorContains(err, "orderService.CancelOrder")
}

func (suite *OrderServiceTestSuite) TestCancelOrder_RepositoryError() {
	dbErr := errors.New("database error")

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
		Return(nil, dbErr).Once()

	err := suite.orderService.CancelOrder(suite.ctx, suite.userID, suite.orderID)

	suite.ErrorIs(err, dbErr)
	suite.ErrorContains(err, "orderService.CancelOrder")
}

func (suite *OrderServiceTestSuite) TestCancelOrder_InvalidOrderStatus() {
	tests := []struct {
		name   string
		status models.OrderStatus
	}{
		{
			name:   "status draft",
			status: models.OrderStatusDraft,
		},
		{
			name:   "status paid",
			status: models.OrderStatusPaid,
		},
		{
			name:   "status canceled",
			status: models.OrderStatusCanceled,
		},
		{
			name:   "status completed",
			status: models.OrderStatusCompleted,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			order := &models.Order{
				ID:        suite.orderID,
				UserID:    &suite.userID,
				SessionID: suite.sessionID,
				Status:    tt.status,
			}

			suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
				RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Once()

			suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
				Return(order, nil).Once()

			err := suite.orderService.CancelOrder(suite.ctx, suite.userID, suite.orderID)

			suite.ErrorIs(err, apperror.ErrInvalidOrderStatus)
			suite.ErrorContains(err, "orderService.CancelOrder")
		})
	}
}

func (suite *OrderServiceTestSuite) TestCancelOrder_Forbidden() {
	order := &models.Order{
		ID:     suite.orderID,
		UserID: new(uuid.New()),
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
		Return(order, nil).Once()

	err := suite.orderService.CancelOrder(suite.ctx, suite.userID, suite.orderID)

	suite.ErrorIs(err, apperror.ErrForbidden)
	suite.ErrorContains(err, "orderService.CancelOrder")
}

// ==================== UpdateOrderStatus Tests ====================

func (suite *OrderServiceTestSuite) TestUpdateOrderStatus_Success() {
	promoCode := "WELCOME10"
	tests := []struct {
		name     string
		callback func()
		status   models.OrderStatus
	}{
		{
			name: "paid",
			callback: func() {
				suite.inventoryService.EXPECT().DeductItems(suite.ctx, mock.Anything).
					Return(nil).Once()
			},
			status: models.OrderStatusPaid,
		},
		{
			name: "canceled",
			callback: func() {
				suite.promocodeService.EXPECT().Rollback(suite.ctx, promoCode, suite.orderID).
					Return(nil).Once()
				suite.inventoryService.EXPECT().ReleaseItems(suite.ctx, mock.Anything).
					Return(nil).Once()
			},
			status: models.OrderStatusCanceled,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			order := &models.Order{
				ID:        suite.orderID,
				Status:    models.OrderStatusPending,
				Promocode: &promoCode,
			}

			suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
				RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Once()

			suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
				Return(order, nil).Once()

			tt.callback()

			suite.orderRepo.EXPECT().Update(suite.ctx, mock.MatchedBy(func(order *models.Order) bool {
				return order.Status == tt.status
			})).Return(nil).Once()

			err := suite.orderService.UpdateOrderStatus(suite.ctx, suite.orderID, tt.status)
			suite.NoError(err)
		})
	}
}

func (suite *OrderServiceTestSuite) TestUpdateOrderStatus_InvalidOrderStatus() {
	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	err := suite.orderService.UpdateOrderStatus(suite.ctx, suite.orderID, "test")

	suite.ErrorIs(err, apperror.ErrInvalidOrderStatus)
	suite.ErrorContains(err, "orderService.UpdateOrderStatus")
}

func (suite *OrderServiceTestSuite) TestUpdateOrderStatus_InvalidTransitionStatus() {
	order := &models.Order{
		ID:     suite.orderID,
		Status: models.OrderStatusCanceled,
	}

	suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

	suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
		Return(order, nil).Once()

	err := suite.orderService.UpdateOrderStatus(suite.ctx, suite.orderID, models.OrderStatusPaid)

	suite.ErrorIs(err, apperror.ErrInvalidOrderStatus)
	suite.ErrorContains(err, "orderService.UpdateOrderStatus")
}

func (suite *OrderServiceTestSuite) TestUpdateOrderStatus_UnsupportedStatus() {
	tests := []struct {
		name      string
		oldStatus models.OrderStatus
		newStatus models.OrderStatus
	}{
		{
			name:      "draft -> pending",
			oldStatus: models.OrderStatusDraft,
			newStatus: models.OrderStatusPending,
		},
		{
			name:      "paid -> completed",
			oldStatus: models.OrderStatusPaid,
			newStatus: models.OrderStatusCompleted,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			order := &models.Order{
				ID:     suite.orderID,
				Status: tt.oldStatus,
			}

			suite.txManager.EXPECT().Wrap(suite.ctx, mock.AnythingOfType("func(context.Context) error")).
				RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
					return fn(ctx)
				}).Once()

			suite.orderRepo.EXPECT().GetByID(suite.ctx, suite.orderID, true).
				Return(order, nil).Once()

			err := suite.orderService.UpdateOrderStatus(suite.ctx, suite.orderID, tt.newStatus)

			suite.Error(err)
			suite.ErrorContains(err, "orderService.UpdateOrderStatus")
			suite.ErrorContains(err, "unsupported status")
		})
	}
}
