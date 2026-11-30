package gorm

import (
	"context"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/internal/repository/gorm/scopes"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type orderRepository struct {
	BaseRepository[models.Order]
}

func NewOrderRepository(db database.Provider) *orderRepository {
	return &orderRepository{
		db: db,
	}
}

func (o *orderRepository) AttachPayment(ctx context.Context, orderID uuid.UUID, providerName string, paymentID string) (bool, error) {
	result := o.db.GetDB(ctx).Model(&models.Order{}).
		Where("id = ? AND status = ? AND payment_id IS NULL AND provider_name IS NULL", orderID, models.OrderStatusPending).
		Updates(map[string]any{"payment_id": paymentID, "provider_name": providerName})

	return result.RowsAffected == 1, repository.HandleError(result.Error)
}

func (o *orderRepository) GetByID(ctx context.Context, id uuid.UUID, preload bool) (*models.Order, error) {
	return findOrder(o.db.GetDB(ctx).Where("id = ?", id), preload)
}

func (o *orderRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID, preload bool) (*models.Order, error) {
	db := o.db.GetDB(ctx).Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).Where("id = ?", id)
	return findOrder(db, preload)
}

func (o *orderRepository) GetByOwner(
	ctx context.Context,
	orderID uuid.UUID,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	preload bool,
) (*models.Order, error) {
	return findOrder(o.byOwner(ctx, orderID, userID, sessionID), preload)
}

func (o *orderRepository) GetByOwnerForUpdate(
	ctx context.Context,
	orderID uuid.UUID,
	userID *uuid.UUID,
	sessionID uuid.UUID,
	preload bool,
) (*models.Order, error) {
	db := o.byOwner(ctx, orderID, userID, sessionID).Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate})
	return findOrder(db, preload)
}

func (o *orderRepository) byOwner(ctx context.Context, orderID uuid.UUID, userID *uuid.UUID, sessionID uuid.UUID) *gorm.DB {
	return o.db.GetDB(ctx).Where("id = ?", orderID).Scopes(scopes.OrderOwner(userID, sessionID))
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
