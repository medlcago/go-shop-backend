package gorm

import (
	"context"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type promoCodeRepository struct {
	BaseRepository[models.Promocode]
}

func NewPromoCodeRepository(db database.Provider) *promoCodeRepository {
	return &promoCodeRepository{
		db: db,
	}
}

func findPromocode(db *gorm.DB, filter repository.GetPromocodeFilter) (*models.Promocode, error) {
	if filter.IncludeDeleted {
		db = db.Unscoped()
	}

	var promocode models.Promocode
	err := db.First(&promocode).Error
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return &promocode, nil
}

func (p *promoCodeRepository) GetByCode(ctx context.Context, code string, filter repository.GetPromocodeFilter) (*models.Promocode, error) {
	db := p.db.GetDB(ctx)
	return findPromocode(db.Where("code = ?", code), filter)
}

func (p *promoCodeRepository) GetByCodeForUpdate(ctx context.Context, code string, filter repository.GetPromocodeFilter) (*models.Promocode, error) {
	db := p.db.GetDB(ctx).Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate})
	return findPromocode(db.Where("code = ?", code), filter)
}

func (p *promoCodeRepository) IncrementUsedCount(ctx context.Context, id uuid.UUID) error {
	db := p.db.GetDB(ctx)

	result := db.Model(&models.Promocode{}).
		Where("id = ?", id).
		Update("used_count", gorm.Expr("used_count + ?", 1))

	if result.Error != nil {
		return repository.HandleError(result.Error)
	}

	if result.RowsAffected == 0 {
		return repository.ErrRecordNotFound
	}

	return nil
}

func (p *promoCodeRepository) DecrementUsedCount(ctx context.Context, id uuid.UUID) error {
	db := p.db.GetDB(ctx)

	result := db.Unscoped().Model(&models.Promocode{}).
		Where("id = ? AND used_count > 0", id).
		Update("used_count", gorm.Expr("used_count - ?", 1))

	if result.Error != nil {
		return repository.HandleError(result.Error)
	}

	if result.RowsAffected == 0 {
		return repository.ErrRecordNotFound
	}

	return nil
}
