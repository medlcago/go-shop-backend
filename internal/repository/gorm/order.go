package gorm

import (
	"context"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/internal/repository/gorm/scopes"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type orderRepository struct {
	db database.Provider
}

func NewOrderRepository(db database.Provider) *orderRepository {
	return &orderRepository{
		db: db,
	}
}

func (o *orderRepository) Create(ctx context.Context, order *models.Order) error {
	db := o.db.GetDB(ctx)

	err := db.Create(order).Error
	return repository.HandleError(err)
}

func (o *orderRepository) Update(ctx context.Context, order *models.Order) error {
	db := o.db.GetDB(ctx)

	err := db.Select("*").Updates(order).Error
	return repository.HandleError(err)
}

func (o *orderRepository) GetByID(ctx context.Context, id uuid.UUID, preload bool) (*models.Order, error) {
	return findOrder(o.db.GetDB(ctx).Where("id = ?", id), preload)
}

func (o *orderRepository) GetByOwner(
	ctx context.Context,
	orderID uuid.UUID,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	preload bool,
) (*models.Order, error) {
	db := o.db.GetDB(ctx).Where("id = ?", orderID).Scopes(scopes.OrderOwner(userID, sessionID))
	return findOrder(db, preload)
}

func findOrder(db *gorm.DB, preload bool) (*models.Order, error) {
	if preload {
		db = db.Scopes(scopes.OrderWithRelations())
	}

	var order models.Order
	if err := db.First(&order).Error; err != nil {
		return nil, repository.HandleError(err)
	}

	return &order, nil
}

func (o *orderRepository) GetListByOwner(
	ctx context.Context,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	filter repository.ListOrderFilter,
) ([]*models.Order, int64, error) {
	db := o.db.GetDB(ctx).Scopes(
		scopes.OrderOwner(userID, sessionID),
		scopes.OrderStatus(filter.Status),
	)

	var total int64
	if err := db.Model(&models.Order{}).Count(&total).Error; err != nil {
		return nil, 0, repository.HandleError(err)
	}

	if total == 0 {
		return nil, 0, nil
	}

	var orders []*models.Order
	err := db.Scopes(
		scopes.OrderWithRelations(),
		scopes.Paginate(filter.Limit, filter.Offset),
	).Find(&orders).Error

	if err != nil {
		return nil, 0, repository.HandleError(err)
	}

	return orders, total, nil
}

func (o *orderRepository) GetByPayment(
	ctx context.Context,
	providerName string,
	paymentID string,
	preload bool,
) (*models.Order, error) {
	db := o.db.GetDB(ctx).Where("provider_name = ? AND payment_id = ?", providerName, paymentID)
	return findOrder(db, preload)
}
