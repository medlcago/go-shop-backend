package gorm

import (
	"context"
	"time"

	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
)

type userRepository struct {
	BaseRepository[models.User]
}

func NewUserRepository(db database.Provider) *userRepository {
	return &userRepository{
		db: db,
	}
}

func (u *userRepository) GetByID(ctx context.Context, id uuid.UUID, filter repository.GetUserFilter) (*models.User, error) {
	db := u.db.GetDB(ctx)

	if filter.IncludeDeleted {
		db = db.Unscoped()
	}

	var user models.User
	err := db.First(&user, id).Error
	return repository.Result(&user, err)
}

func (u *userRepository) GetByEmail(ctx context.Context, email string, filter repository.GetUserFilter) (*models.User, error) {
	db := u.db.GetDB(ctx)

	if filter.IncludeDeleted {
		db = db.Unscoped()
	}

	var user models.User
	err := db.Where("email = ?", email).First(&user).Error
	return repository.Result(&user, err)
}

func (u *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	db := u.db.GetDB(ctx)

	var exists bool
	err := db.Raw("SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)", email).Scan(&exists).Error
	return repository.Result(exists, err)
}

func (u *userRepository) MarkEmailConfirmed(ctx context.Context, userID uuid.UUID, confirmedAt time.Time) (bool, error) {
	result := u.db.GetDB(ctx).Model(&models.User{}).
		Where("id = ? AND email_confirmed_at IS NULL", userID).
		Update("email_confirmed_at", confirmedAt)
	return repository.Result(result.RowsAffected > 0, result.Error)
}
