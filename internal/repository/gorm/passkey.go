package gorm

import (
	"context"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
)

type passkeyRepository struct {
	BaseRepository[models.PasskeyCredential]
}

func NewPasskeyRepository(db database.Provider) *passkeyRepository {
	return &passkeyRepository{
		db: db,
	}
}

func (p *passkeyRepository) GetListByUser(ctx context.Context, userID uuid.UUID) ([]models.PasskeyCredential, error) {
	db := p.db.GetDB(ctx)

	var passkeys []models.PasskeyCredential
	err := db.Where("user_id = ?", userID).Find(&passkeys).Error
	return repository.Result(passkeys, err)
}

func (p *passkeyRepository) GetByCredentialID(ctx context.Context, credentialID []byte) (*models.PasskeyCredential, error) {
	db := p.db.GetDB(ctx)

	var passkey models.PasskeyCredential
	err := db.Where("credential_id = ?", credentialID).First(&passkey).Error
	return repository.Result(&passkey, err)
}

func (p *passkeyRepository) GetByUser(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*models.PasskeyCredential, error) {
	db := p.db.GetDB(ctx)

	var passkey models.PasskeyCredential
	err := db.Where("id = ? AND user_id = ?", id, userID).First(&passkey).Error
	return repository.Result(&passkey, err)
}

func (p *passkeyRepository) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	db := p.db.GetDB(ctx)
	return p.affected(db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.PasskeyCredential{}))
}
