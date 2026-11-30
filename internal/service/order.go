package service

import (
	"context"
	"fmt"
	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/operations"
	"go-shop-backend/internal/repository"
	"go-shop-backend/internal/tasks"
	"go-shop-backend/internal/upload"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/database"
	"go-shop-backend/pkg/mapper"
	"time"

	"github.com/google/uuid"
)

type AddressQuery interface {
	GetByUser(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*models.Address, error)
}

type orderService struct {
	orderRepo        repository.OrderRepository
	orderItemRepo    repository.OrderItemRepository
	addressQuery     AddressQuery
	orderTask        tasks.OrderTask
	txManager        database.TxManager
	orderCancelDelay time.Duration
	publicURLBuilder upload.PublicURLBuilder
	inventoryService operations.InventoryService
	promocodeService operations.PromocodeService
}

func NewOrderService(
	orderRepo repository.OrderRepository,
	orderItemRepo repository.OrderItemRepository,
	addressQuery AddressQuery,
	orderTask tasks.OrderTask,
	txManager database.TxManager,
	orderCancelDelay time.Duration,
	publicURLBuilder upload.PublicURLBuilder,
	inventoryService operations.InventoryService,
	promocodeService operations.PromocodeService,
) *orderService {
	return &orderService{
		orderRepo:        orderRepo,
		orderItemRepo:    orderItemRepo,
		addressQuery:     addressQuery,
		orderTask:        orderTask,
		txManager:        txManager,
		orderCancelDelay: orderCancelDelay,
		publicURLBuilder: publicURLBuilder,
		inventoryService: inventoryService,
		promocodeService: promocodeService,
	}
}

func (o *orderService) CreateOrder(
	ctx context.Context,
	userID *uuid.UUID,
	sessionID uuid.UUID,
) (*dto.OrderResponse, error) {
	const op = "orderService.CreateOrder"

	order := &models.Order{
		UserID:    userID,
		SessionID: sessionID,
		Status:    models.OrderStatusDraft,
	}

	if err := o.orderRepo.Create(ctx, order); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	response, err := o.mapOrder(order)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) GetOrder(
	ctx context.Context,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	orderID uuid.UUID,
) (*dto.OrderResponse, error) {
	const op = "orderService.GetOrder"

	order, err := o.orderRepo.GetByOwner(ctx, orderID, userID, sessionID, true)
	switch {
	case repository.IsRecordNotFound(err):
		return nil, apperror.Wrap(op, apperror.ErrForbidden)
	case err != nil:
		return nil, apperror.Wrap(op, err)
	}

	response, err := o.mapOrder(order)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) GetOrders(
	ctx context.Context,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	req dto.ListOrderRequest,
) ([]*dto.OrderResponse, int64, error) {
	const op = "orderService.GetOrders"

	filter := repository.ListOrderFilter{
		Limit:  req.Limit,
		Offset: req.Offset,
		Status: req.Status,
	}

	orders, total, err := o.orderRepo.GetListByOwner(ctx, userID, sessionID, filter)
	if err != nil {
		return nil, 0, apperror.Wrap(op, err)
	}

	response, err := o.mapOrders(orders)
	if err != nil {
		return nil, 0, apperror.Wrap(op, err)
	}

	return response, total, nil
}

func (o *orderService) AddItem(
	ctx context.Context,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	orderID uuid.UUID,
	req dto.AddOrderItemRequest,
) (*dto.OrderResponse, error) {
	const op = "orderService.AddItem"

	if req.Quantity <= 0 {
		return nil, apperror.Wrap(op, apperror.ErrInvalidQuantity)
	}

	order, err := database.Transaction(ctx, o.txManager, func(ctx context.Context) (*models.Order, error) {
		order, err := o.getOrderByOwnerForUpdate(ctx, orderID, userID, sessionID, false)
		if err != nil {
			return nil, err
		}

		if order.Status != models.OrderStatusDraft {
			return nil, apperror.ErrInvalidOrderStatus
		}

		product, err := o.inventoryService.CheckProduct(ctx, req.ProductID, req.Quantity)
		if err != nil {
			return nil, err
		}

		item := &models.OrderItem{
			OrderID:     orderID,
			ProductID:   product.ID,
			ProductName: product.Name,
			Quantity:    req.Quantity,
			UnitPrice:   product.Price,
		}

		if err := o.orderItemRepo.Upsert(ctx, item); err != nil {
			return nil, err
		}

		return o.recalculateOrder(ctx, orderID, userID)
	})

	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	response, err := o.mapOrder(order)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) RemoveItem(
	ctx context.Context,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	orderID uuid.UUID,
	itemID uuid.UUID,
) (*dto.OrderResponse, error) {
	const op = "orderService.RemoveItem"

	order, err := database.Transaction(ctx, o.txManager, func(ctx context.Context) (*models.Order, error) {
		order, err := o.getOrderByOwnerForUpdate(ctx, orderID, userID, sessionID, false)
		if err != nil {
			return nil, err
		}

		if order.Status != models.OrderStatusDraft {
			return nil, apperror.ErrInvalidOrderStatus
		}

		switch err := o.orderItemRepo.Remove(ctx, orderID, itemID); {
		case repository.IsRecordNotFound(err):
			return nil, apperror.ErrItemNotFound
		case err != nil:
			return nil, err
		}

		return o.recalculateOrder(ctx, orderID, userID)
	})

	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	response, err := o.mapOrder(order)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) Clear(
	ctx context.Context,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	orderID uuid.UUID,
) (*dto.OrderResponse, error) {
	const op = "orderService.Clear"

	order, err := database.Transaction(ctx, o.txManager, func(ctx context.Context) (*models.Order, error) {
		order, err := o.getOrderByOwnerForUpdate(ctx, orderID, userID, sessionID, false)
		if err != nil {
			return nil, err
		}

		if order.Status != models.OrderStatusDraft {
			return nil, apperror.ErrInvalidOrderStatus
		}

		if err := o.orderItemRepo.Clear(ctx, orderID); err != nil {
			return nil, err
		}

		return o.recalculateOrder(ctx, orderID, userID)
	})

	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	response, err := o.mapOrder(order)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) ApplyPromocode(
	ctx context.Context,
	userID uuid.UUID,
	sessionID uuid.UUID,
	orderID uuid.UUID,
	req dto.ApplyPromocodeRequest,
) (*dto.OrderResponse, error) {
	const op = "orderService.ApplyPromocode"

	response, err := o.setPromocode(ctx, userID, sessionID, orderID, &req.Code)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) RemovePromocode(
	ctx context.Context,
	userID uuid.UUID,
	sessionID uuid.UUID,
	orderID uuid.UUID,
) (*dto.OrderResponse, error) {
	const op = "orderService.RemovePromocode"

	response, err := o.setPromocode(ctx, userID, sessionID, orderID, nil)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) setPromocode(
	ctx context.Context,
	userID uuid.UUID,
	sessionID uuid.UUID,
	orderID uuid.UUID,
	code *string,
) (*dto.OrderResponse, error) {
	const op = "orderService.setPromocode"

	order, err := database.Transaction(ctx, o.txManager, func(ctx context.Context) (*models.Order, error) {
		order, err := o.getOrderByOwnerForUpdate(ctx, orderID, &userID, sessionID, true)
		if err != nil {
			return nil, err
		}

		if !order.IsGuestOrder() && !order.IsOwnedBy(userID) {
			return nil, apperror.ErrForbidden
		}

		if order.Status != models.OrderStatusDraft {
			return nil, apperror.ErrInvalidOrderStatus
		}

		order.Recalculate()
		if code == nil {
			order.Promocode, order.Discount = nil, 0
		} else {
			promo, discount, err := o.promocodeService.ValidateAndCalculate(ctx, userID, *code, order.TotalAmount)
			if err != nil {
				return nil, err
			}

			order.Promocode, order.Discount = &promo.Code, discount
		}

		if err := o.orderRepo.Update(ctx, order); err != nil {
			return nil, err
		}

		return order, nil
	})

	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return o.mapOrder(order)
}

func (o *orderService) Checkout(
	ctx context.Context,
	userID uuid.UUID,
	sessionID uuid.UUID,
	orderID uuid.UUID,
	req dto.OrderCheckoutRequest,
) (*dto.OrderResponse, error) {
	const op = "orderService.Checkout"

	order, err := database.Transaction(ctx, o.txManager, func(ctx context.Context) (*models.Order, error) {
		address, err := o.addressQuery.GetByUser(ctx, req.AddressID, userID)
		switch {
		case repository.IsRecordNotFound(err):
			return nil, apperror.ErrAddressNotFound
		case err != nil:
			return nil, err
		}

		order, err := o.getOrderByOwnerForUpdate(ctx, orderID, &userID, sessionID, true)
		if err != nil {
			return nil, err
		}

		// If the order does not have a user, we link the order to the user
		if order.UserID == nil {
			order.UserID = &userID
		}

		if !order.IsOwnedBy(userID) {
			return nil, apperror.ErrForbidden
		}

		if err := order.Checkout(); err != nil {
			return nil, err
		}

		order.Discount = 0
		if order.Promocode != nil {
			discount, err := o.promocodeService.Apply(ctx, order.ID, userID, *order.Promocode, order.TotalAmount)
			switch {
			case operations.IsPromocodeUnavailable(err):
				order.Promocode = nil
			case err != nil:
				return nil, err
			default:
				order.Discount = discount
			}
		}

		if err := o.inventoryService.ReserveItems(ctx, o.mapOrderItemsToInventoryItems(order.Items)); err != nil {
			return nil, err
		}

		order.ExpiresAt = new(time.Now().UTC().Add(o.orderCancelDelay))
		order.Address = address

		if err := o.orderRepo.Update(ctx, order); err != nil {
			return nil, err
		}

		payload := tasks.CancelOrderPayload{
			UserID:  userID,
			OrderID: orderID,
		}
		if err := o.orderTask.EnqueueCancelOrder(ctx, payload, o.orderCancelDelay); err != nil {
			return nil, err
		}

		return order, nil
	})

	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	response, err := o.mapOrder(order)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status models.OrderStatus) error {
	const op = "orderService.UpdateOrderStatus"

	err := o.txManager.Wrap(ctx, func(ctx context.Context) error {
		if !status.IsValid() {
			return apperror.ErrInvalidOrderStatus
		}

		order, err := o.getOrderByIDForUpdate(ctx, orderID)
		if err != nil {
			return err
		}

		if order.Status == status {
			return nil
		}

		switch status {
		case models.OrderStatusPaid:
			if err := o.payOrder(ctx, order); err != nil {
				return err
			}
		case models.OrderStatusCanceled:
			if err := o.cancelOrder(ctx, order); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported status: %s", status)
		}

		return o.orderRepo.Update(ctx, order)
	})

	if err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (o *orderService) CancelOrder(ctx context.Context, userID uuid.UUID, orderID uuid.UUID) error {
	const op = "orderService.CancelOrder"

	err := o.txManager.Wrap(ctx, func(ctx context.Context) error {
		order, err := o.getOrderByIDForUpdate(ctx, orderID)
		if err != nil {
			return err
		}

		if !order.IsOwnedBy(userID) {
			return apperror.ErrForbidden
		}

		if order.Status == models.OrderStatusCanceled {
			return nil
		}

		if err := o.cancelOrder(ctx, order); err != nil {
			return err
		}

		return o.orderRepo.Update(ctx, order)
	})

	if err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (o *orderService) payOrder(ctx context.Context, order *models.Order) error {
	const op = "orderService.payOrder"

	if err := order.Pay(); err != nil {
		return apperror.Wrap(op, err)
	}

	if err := o.inventoryService.DeductItems(ctx, o.mapOrderItemsToInventoryItems(order.Items)); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (o *orderService) cancelOrder(ctx context.Context, order *models.Order) error {
	const op = "orderService.cancelOrder"

	if err := order.Cancel(); err != nil {
		return apperror.Wrap(op, err)
	}

	if order.Promocode != nil {
		if err := o.promocodeService.Rollback(ctx, *order.Promocode, order.ID); err != nil {
			return apperror.Wrap(op, err)
		}
	}

	if err := o.inventoryService.ReleaseItems(ctx, o.mapOrderItemsToInventoryItems(order.Items)); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (o *orderService) recalculateOrder(ctx context.Context, orderID uuid.UUID, userID *uuid.UUID) (*models.Order, error) {
	const op = "orderService.recalculateOrder"

	// The caller already holds the order lock. Reload after changing its items.
	order, err := o.orderRepo.GetByID(ctx, orderID, true)
	switch {
	case repository.IsRecordNotFound(err):
		return nil, apperror.Wrap(op, apperror.ErrOrderNotFound)
	case err != nil:
		return nil, apperror.Wrap(op, err)
	}

	order.Recalculate()
	order.Discount = 0
	if order.Promocode != nil {
		if order.UserID != nil {
			userID = order.UserID
		}
		if userID == nil || !order.HasItems() {
			order.Promocode = nil
		} else {
			_, discount, err := o.promocodeService.ValidateAndCalculate(ctx, *userID, *order.Promocode, order.TotalAmount)
			switch {
			case operations.IsPromocodeUnavailable(err):
				order.Promocode = nil
			case err != nil:
				return nil, apperror.Wrap(op, err)
			default:
				order.Discount = discount
			}
		}
	}

	if err := o.orderRepo.Update(ctx, order); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return order, nil
}

func (o *orderService) getOrderByOwnerForUpdate(
	ctx context.Context,
	orderID uuid.UUID,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	preload bool,
) (*models.Order, error) {
	const op = "orderService.getOrderByOwnerForUpdate"

	order, err := o.orderRepo.GetByOwnerForUpdate(ctx, orderID, userID, sessionID, preload)
	switch {
	case repository.IsRecordNotFound(err):
		return nil, apperror.Wrap(op, apperror.ErrForbidden)
	case err != nil:
		return nil, apperror.Wrap(op, err)
	default:
		return order, nil
	}
}

func (o *orderService) getOrderByIDForUpdate(
	ctx context.Context,
	orderID uuid.UUID,
) (*models.Order, error) {
	const op = "orderService.getOrderByIDForUpdate"

	order, err := o.orderRepo.GetByIDForUpdate(ctx, orderID, true)
	switch {
	case repository.IsRecordNotFound(err):
		return nil, apperror.Wrap(op, apperror.ErrOrderNotFound)
	case err != nil:
		return nil, apperror.Wrap(op, err)
	default:
		return order, nil
	}
}

func (o *orderService) mapOrder(order *models.Order) (*dto.OrderResponse, error) {
	const op = "orderService.mapOrder"

	for _, item := range order.Items {
		upload.AssignPublicURLs(item.Product.Uploads, o.publicURLBuilder)
	}

	response, err := mapper.MapOne[*models.Order, dto.OrderResponse](order)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) mapOrders(orders []*models.Order) ([]*dto.OrderResponse, error) {
	const op = "orderService.mapOrders"

	for _, order := range orders {
		for _, item := range order.Items {
			upload.AssignPublicURLs(item.Product.Uploads, o.publicURLBuilder)
		}
	}

	response, err := mapper.MapList[*models.Order, *dto.OrderResponse](orders)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (o *orderService) mapOrderItemsToInventoryItems(orderItems []models.OrderItem) []operations.InventoryItem {
	inventoryItems := make([]operations.InventoryItem, 0, len(orderItems))

	for _, item := range orderItems {
		inventoryItems = append(inventoryItems, operations.InventoryItem{
			ItemID:    item.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	return inventoryItems
}
