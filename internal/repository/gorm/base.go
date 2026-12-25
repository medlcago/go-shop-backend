package gorm

import (
	"context"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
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
	return b.affected(db.Select("*").Omit(clause.Associations).Updates(model))
}

func (b *BaseRepository[T]) Delete(ctx context.Context, id uuid.UUID) error {
	db := b.db.GetDB(ctx)
	model := new(T)
	return b.affected(db.Where("id = ?", id).Delete(model))

}

func (b *BaseRepository[T]) affected(db *gorm.DB) error {
	if db.Error != nil {
		return repository.HandleError(db.Error)
	}

	if db.RowsAffected == 0 {
		return repository.ErrRecordNotFound
	}

	return nil
}
