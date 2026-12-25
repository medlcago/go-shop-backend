package gorm

import (
	"context"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
)

type userPromocodeUsageRepository struct {
	BaseRepository[models.UserPromocodeUsage]
}

func NewUserPromocodeUsageRepository(db database.Provider) *userPromocodeUsageRepository {
	return &userPromocodeUsageRepository{
		db: db,
	}
}

func (u *userPromocodeUsageRepository) IsUsedByUser(ctx context.Context, userID uuid.UUID, promocodeID uuid.UUID) (bool, error) {
	db := u.db.GetDB(ctx)

	usage := db.Model(&models.UserPromocodeUsage{}).
		Select("1").
		Where("user_id = ? AND promocode_id = ?", userID, promocodeID)

	var exists bool
	err := db.Raw("SELECT EXISTS (?)", usage).Scan(&exists).Error
	return repository.Result(exists, err)
}

func (u *userPromocodeUsageRepository) DeleteByOrderAndPromocode(ctx context.Context, orderID uuid.UUID, promocodeID uuid.UUID) error {
	db := u.db.GetDB(ctx)

	result := db.
		Where("order_id = ? AND promocode_id = ?", orderID, promocodeID).
		Delete(&models.UserPromocodeUsage{})

	return u.affected(result)
}
