package gorm

import (
	"context"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/internal/repository/gorm/scopes"
	"go-shop-backend/pkg/database"
)

type categoryRepository struct {
	BaseRepository[models.Category]
}

func NewCategoryRepository(db database.Provider) *categoryRepository {
	return &categoryRepository{
		db: db,
	}
}

func (c *categoryRepository) ListCategories(ctx context.Context, filter repository.ListCategoryFilter) ([]*models.Category, int64, error) {
	db := c.db.GetDB(ctx)

	db = db.Model(&models.Category{}).
		Scopes(
			scopes.CategoryWithParentID(filter.ID),
		)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, repository.HandleError(err)
	}

	if total == 0 {
		return nil, 0, nil
	}

	var categories []*models.Category
	if err := db.
		Scopes(
			scopes.Paginate(filter.Limit, filter.Offset),
		).
		Select(`
		categories.*,
		EXISTS (
			SELECT 1
			FROM categories c2
			WHERE c2.parent_id = categories.id
			AND c2.deleted_at IS NULL
		) AS has_children
	`).
		Order("sort_order DESC, created_at DESC").
		Find(&categories).Error; err != nil {
		return nil, 0, repository.HandleError(err)
	}

	return categories, total, nil
}
