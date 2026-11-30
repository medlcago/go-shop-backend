package gorm

import (
	"context"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

type BaseRepository[T any] struct {
	db database.Provider
}

func (b *BaseRepository[T]) Create(ctx context.Context, model *T) error {
	return repository.HandleError(b.db.GetDB(ctx).Create(model).Error)
}

func (b *BaseRepository[T]) Update(ctx context.Context, model *T) error {
	db := b.db.GetDB(ctx)

	result := db.Select("*").Omit(clause.Associations).Updates(model)
	if result.Error != nil {
		return repository.HandleError(result.Error)
	}

	if result.RowsAffected == 0 {
		return repository.ErrRecordNotFound
	}

	return nil
}

func (b *BaseRepository[T]) Delete(ctx context.Context, id uuid.UUID) error {
	db := b.db.GetDB(ctx)
	model := new(T)

	result := db.Where("id = ?", id).Delete(model)
	if result.Error != nil {
		return repository.HandleError(result.Error)
	}

	if result.RowsAffected == 0 {
		return repository.ErrRecordNotFound
	}

	return nil
}
