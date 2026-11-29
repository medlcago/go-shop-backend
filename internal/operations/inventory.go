package operations

import (
	"context"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/database"

	"github.com/google/uuid"
)

type InventoryItem struct {
	ItemID    uuid.UUID
	ProductID uuid.UUID
	Quantity  int
}

type InventoryService interface {
	CheckProduct(ctx context.Context, productID uuid.UUID, quantity int) (*models.Product, error)
	ReserveItems(ctx context.Context, items []InventoryItem) error
	ReleaseItems(ctx context.Context, items []InventoryItem) error
	DeductItems(ctx context.Context, items []InventoryItem) error
}

type inventoryService struct {
	productRepo repository.ProductRepository
	txManager   database.TxManager
}

func NewInventoryService(
	productRepo repository.ProductRepository,
	txManager database.TxManager,
) *inventoryService {
	return &inventoryService{
		productRepo: productRepo,
		txManager:   txManager,
	}
}

func (i *inventoryService) CheckProduct(ctx context.Context, productID uuid.UUID, quantity int) (*models.Product, error) {
	const op = "inventoryService.CheckProduct"

	product, err := i.productRepo.GetByID(ctx, productID, false)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperror.Wrap(op, apperror.ErrProductNotFound)
		}

		return nil, apperror.Wrap(op, err)
	}

	if !product.IsActive {
		return nil, apperror.Wrap(op, apperror.ErrProductNotActive)
	}

	if product.Available() < quantity {
		return nil, apperror.Wrap(op, apperror.ErrInsufficientStock)
	}

	return product, nil
}

func (i *inventoryService) ReserveItems(ctx context.Context, items []InventoryItem) error {
	const op = "inventoryService.ReserveItems"

	if err := i.applyOnProducts(ctx, items, "reserve", (*models.Product).Reserve); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (i *inventoryService) ReleaseItems(ctx context.Context, items []InventoryItem) error {
	const op = "inventoryService.ReleaseItems"

	if err := i.applyOnProducts(ctx, items, "release", (*models.Product).Release); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil

}

func (i *inventoryService) DeductItems(ctx context.Context, items []InventoryItem) error {
	const op = "inventoryService.DeductItems"

	if err := i.applyOnProducts(ctx, items, "deduct", (*models.Product).Deduct); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (i *inventoryService) applyOnProducts(
	ctx context.Context,
	items []InventoryItem,
	actionName string,
	action func(p *models.Product, qty int) error,
) error {
	const op = "inventoryService.applyOnProducts"

	err := i.txManager.Wrap(ctx, func(ctx context.Context) error {
		productIDs := make([]uuid.UUID, 0, len(items))
		for _, item := range items {
			productIDs = append(productIDs, item.ProductID)
		}

		products, err := i.productRepo.GetByIDsForUpdate(ctx, productIDs)
		if err != nil {
			return err
		}

		productMap := make(map[uuid.UUID]*models.Product, len(products))
		for _, p := range products {
			productMap[p.ID] = p
		}

		var unavailableItems []apperror.UnavailableItem

		for _, item := range items {
			product := productMap[item.ProductID]
			if product == nil {
				unavailableItems = append(unavailableItems, apperror.UnavailableItem{
					ID:           item.ItemID,
					ProductID:    item.ProductID,
					RequestedQty: item.Quantity,
					Action:       actionName,
					Reason:       "PRODUCT_NOT_FOUND",
				})
				continue
			}

			if err := action(product, item.Quantity); err != nil {
				unavailableItems = append(unavailableItems, apperror.UnavailableItem{
					ID:           item.ItemID,
					ProductID:    product.ID,
					RequestedQty: item.Quantity,
					AvailableQty: product.Available(),
					Action:       actionName,
					Reason:       err.Error(),
				})
				continue
			}
		}

		if len(unavailableItems) > 0 {
			return apperror.UnavailableItemsError(unavailableItems)
		}

		if err := i.productRepo.BulkUpsert(ctx, products); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}
