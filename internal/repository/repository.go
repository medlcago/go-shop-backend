package repository

import (
	"context"
	"time"

	"go-shop-backend/internal/models"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uuid.UUID, filter GetUserFilter) (*models.User, error)
	GetByEmail(ctx context.Context, email string, filter GetUserFilter) (*models.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	Update(ctx context.Context, user *models.User) error
	MarkEmailConfirmed(ctx context.Context, userID uuid.UUID, confirmedAt time.Time) (bool, error)
}

type ProductRepository interface {
	GetByID(ctx context.Context, id uuid.UUID, preload bool) (*models.Product, error)
	ListProducts(ctx context.Context, filter ListProductFilter) ([]*models.Product, int64, error)
	Create(ctx context.Context, product *models.Product) error
	Update(ctx context.Context, product *models.Product) error
	BulkUpsert(ctx context.Context, products []*models.Product) error
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	GetByIDsForUpdate(ctx context.Context, ids []uuid.UUID) ([]*models.Product, error)
	Search(ctx context.Context, filter SearchProductFilter) ([]*models.Product, int64, error)
}

type CategoryRepository interface {
	ListCategories(ctx context.Context, filter ListCategoryFilter) ([]*models.Category, int64, error)
}

type UploadRepository interface {
	Create(ctx context.Context, req *models.Upload) error
	ExistsByObjectKey(ctx context.Context, objectKey string) (bool, error)
	Count(ctx context.Context, entityType string, entityID uuid.UUID) (int64, error)
}

type OrderRepository interface {
	Create(ctx context.Context, order *models.Order) error
	Update(ctx context.Context, order *models.Order) error
	AttachPayment(ctx context.Context, orderID uuid.UUID, providerName string, paymentID string) (bool, error)
	GetByID(ctx context.Context, id uuid.UUID, preload bool) (*models.Order, error)
	GetByIDForUpdate(ctx context.Context, id uuid.UUID, preload bool) (*models.Order, error)
	GetByOwner(ctx context.Context, orderID uuid.UUID, userID *uuid.UUID, sessionID uuid.UUID, preload bool) (*models.Order, error)
	GetByOwnerForUpdate(ctx context.Context, orderID uuid.UUID, userID *uuid.UUID, sessionID uuid.UUID, preload bool) (*models.Order, error)
	GetListByOwner(ctx context.Context, userID *uuid.UUID, sessionID uuid.UUID, filter ListOrderFilter) ([]*models.Order, int64, error)
	GetByPayment(ctx context.Context, providerName string, paymentID string, preload bool) (*models.Order, error)
}

type OrderItemRepository interface {
	Upsert(ctx context.Context, orderItem *models.OrderItem) error
	Remove(ctx context.Context, orderID uuid.UUID, itemID uuid.UUID) error
	Clear(ctx context.Context, orderID uuid.UUID) error
}

type WishlistRepository interface {
	Create(ctx context.Context, wishlist *models.Wishlist) error
	Update(ctx context.Context, wishlist *models.Wishlist) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID, preload bool) (*models.Wishlist, error)
	GetByShareToken(ctx context.Context, token string, preload bool) (*models.Wishlist, error)
	GetListByUser(ctx context.Context, userID uuid.UUID, filter ListWishlistFilter) ([]*models.Wishlist, int64, error)
}

type WishlistItemRepository interface {
	GetItem(ctx context.Context, wishlistID uuid.UUID, itemID uuid.UUID) (*models.WishlistItem, error)
	Create(ctx context.Context, item *models.WishlistItem) error
	Update(ctx context.Context, item *models.WishlistItem) error
	RemoveItem(ctx context.Context, wishlistID uuid.UUID, itemID uuid.UUID) error
	ProductExistsInWishlist(ctx context.Context, wishlistID uuid.UUID, productID uuid.UUID) (bool, error)
}

type AddressRepository interface {
	Create(ctx context.Context, address *models.Address) error
	GetByUser(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*models.Address, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]*models.Address, error)
	Update(ctx context.Context, address *models.Address) error
	Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	SetDefault(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

type UserPaymentMethodRepository interface {
	Upsert(ctx context.Context, paymentMethod *models.UserPaymentMethod) error
	GetByProvider(ctx context.Context, id uuid.UUID, userID uuid.UUID, providerName string) (*models.UserPaymentMethod, error)
	GetListByUser(ctx context.Context, userID uuid.UUID) ([]*models.UserPaymentMethod, int64, error)
	SetDefault(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

type PasskeyRepository interface {
	GetListByUser(ctx context.Context, userID uuid.UUID) ([]models.PasskeyCredential, error)
	GetByCredentialID(ctx context.Context, credentialID []byte) (*models.PasskeyCredential, error)
	GetByUser(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*models.PasskeyCredential, error)
	Create(ctx context.Context, credential *models.PasskeyCredential) error
	Update(ctx context.Context, credential *models.PasskeyCredential) error
	Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

type FavoriteRepository interface {
	Add(ctx context.Context, favorite *models.Favorite) error
	GetListByUser(ctx context.Context, userID uuid.UUID) ([]*models.FavoriteProductProjection, int64, error)
	Exists(ctx context.Context, productID uuid.UUID, userID uuid.UUID) (bool, error)
	Remove(ctx context.Context, productID uuid.UUID, userID uuid.UUID) error
}

type PromocodeRepository interface {
	GetByCode(ctx context.Context, code string, filter GetPromocodeFilter) (*models.Promocode, error)
	GetByCodeForUpdate(ctx context.Context, code string, filter GetPromocodeFilter) (*models.Promocode, error)
	IncrementUsedCount(ctx context.Context, id uuid.UUID) error
	DecrementUsedCount(ctx context.Context, id uuid.UUID) error
}

type UserPromocodeUsageRepository interface {
	Create(ctx context.Context, userPromoUsage *models.UserPromocodeUsage) error
	IsUsedByUser(ctx context.Context, userID uuid.UUID, promocodeID uuid.UUID) (bool, error)
	DeleteByOrderAndPromocode(ctx context.Context, orderID uuid.UUID, promocodeID uuid.UUID) error
}

type EmailConfirmationCodeRepository interface {
	CreateIfAbsent(
		ctx context.Context,
		userID uuid.UUID,
		code string,
		ttl time.Duration,
	) (bool, error)

	Get(ctx context.Context, userID uuid.UUID) (string, error)

	DeleteIfMatches(ctx context.Context, userID uuid.UUID, code string) error
}

type TokenRevocationRepository interface {
	// Revoke returns false when the token is expired or already revoked.
	Revoke(
		ctx context.Context,
		tokenID string,
		tokenType string,
		expiresAt time.Time,
	) (bool, error)
}
