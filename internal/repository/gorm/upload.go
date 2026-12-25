package gorm

import (
	"context"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
)

type uploadRepository struct {
	BaseRepository[models.Upload]
}

func NewUploadRepository(db database.Provider) *uploadRepository {
	return &uploadRepository{
		db: db,
	}
}

func (u *uploadRepository) ExistsByObjectKey(ctx context.Context, objectKey string) (bool, error) {
	db := u.db.GetDB(ctx)

	var exists bool
	err := db.Raw("SELECT EXISTS(SELECT 1 FROM uploads WHERE object_key = ?)", objectKey).Scan(&exists).Error
	return repository.Result(exists, err)
}

func (u *uploadRepository) Count(ctx context.Context, entityType string, entityID uuid.UUID) (int64, error) {
	db := u.db.GetDB(ctx)

	var count int64
	err := db.Model(&models.Upload{}).
		Where("entity_type = ? AND entity_id = ?",
			entityType, entityID).
		Count(&count).Error

	return repository.Result(count, err)
}
