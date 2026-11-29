package operations

import (
	"context"
	"errors"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/database"
	"strings"
	"time"

	"github.com/google/uuid"
)

// minFinalAmount is the minimum payable amount after a discount, in kopecks.
const minFinalAmount int64 = 200

type PromocodeService interface {
	ValidateAndCalculate(ctx context.Context, userID uuid.UUID, code string, orderAmount int64) (*models.Promocode, int64, error)
	Apply(ctx context.Context, orderID uuid.UUID, userID uuid.UUID, code string, orderAmount int64) (int64, error)
	Rollback(ctx context.Context, code string, orderID uuid.UUID) error
}

type promocodeService struct {
	promocodeRepository          repository.PromocodeRepository
	userPromocodeUsageRepository repository.UserPromocodeUsageRepository
	txManager                    database.TxManager
}

func NewPromocodeService(
	promocodeRepository repository.PromocodeRepository,
	userPromocodeUsageRepository repository.UserPromocodeUsageRepository,
	txManager database.TxManager,
) *promocodeService {
	return &promocodeService{
		promocodeRepository:          promocodeRepository,
		userPromocodeUsageRepository: userPromocodeUsageRepository,
		txManager:                    txManager,
	}
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func IsPromocodeUnavailable(err error) bool {
	return errors.Is(err, apperror.ErrPromocodeNotFound) ||
		errors.Is(err, apperror.ErrPromocodeExpired) ||
		errors.Is(err, apperror.ErrPromocodeUsageLimitExceeded) ||
		errors.Is(err, apperror.ErrOrderAmountBelowMinimum) ||
		errors.Is(err, apperror.ErrPromocodeAlreadyUsed) ||
		errors.Is(err, apperror.ErrPromocodeNoDiscount)
}

func (s *promocodeService) ValidateAndCalculate(ctx context.Context, userID uuid.UUID, code string, orderAmount int64) (*models.Promocode, int64, error) {
	const op = "promocode.service.ValidateAndCalculate"

	promocode, err := s.promocodeRepository.GetByCode(ctx, normalizeCode(code), repository.GetPromocodeFilter{
		IncludeDeleted: false,
	})
	if repository.IsRecordNotFound(err) {
		err = apperror.ErrPromocodeNotFound
	}
	if err != nil {
		return nil, 0, apperror.Wrap(op, err)
	}

	discount, err := s.validateAndCalculate(ctx, userID, promocode, orderAmount)
	if err != nil {
		return nil, 0, apperror.Wrap(op, err)
	}

	return promocode, discount, nil
}

func calculateDiscount(promo *models.Promocode, orderAmount int64) int64 {
	if orderAmount <= minFinalAmount || promo.DiscountValue <= 0 {
		return 0
	}

	var discount int64
	switch promo.DiscountType {
	case models.DiscountPercentage:
		percentage := promo.DiscountValue
		if percentage > 100 {
			return 0
		}

		// Split the multiplication to avoid overflowing an int64 amount.
		discount = orderAmount/100*percentage + orderAmount%100*percentage/100
		if promo.MaxDiscount != nil {
			discount = min(discount, *promo.MaxDiscount)
		}
	case models.DiscountFixed:
		discount = promo.DiscountValue
	default:
		return 0
	}

	return max(0, min(discount, orderAmount-minFinalAmount))
}

func (s *promocodeService) validateAndCalculate(ctx context.Context, userID uuid.UUID, promocode *models.Promocode, orderAmount int64) (int64, error) {
	const op = "promocode.service.validateAndCalculate"

	switch {
	case !promocode.IsActive:
		return 0, apperror.Wrap(op, apperror.ErrPromocodeInactive)
	case promocode.ExpiresAt != nil && !time.Now().Before(*promocode.ExpiresAt):
		return 0, apperror.Wrap(op, apperror.ErrPromocodeExpired)
	case promocode.MaxUses > 0 && promocode.UsedCount >= promocode.MaxUses:
		return 0, apperror.Wrap(op, apperror.ErrPromocodeUsageLimitExceeded)
	case orderAmount < promocode.MinOrderAmount:
		return 0, apperror.Wrap(op, apperror.ErrOrderAmountBelowMinimum)
	}

	discount := calculateDiscount(promocode, orderAmount)
	if discount == 0 {
		return 0, apperror.Wrap(op, apperror.ErrPromocodeNoDiscount)
	}

	used, err := s.userPromocodeUsageRepository.IsUsedByUser(ctx, userID, promocode.ID)
	if err != nil {
		return 0, apperror.Wrap(op, err)
	}
	if used {
		return 0, apperror.Wrap(op, apperror.ErrPromocodeAlreadyUsed)
	}

	return discount, nil
}

func (s *promocodeService) Apply(ctx context.Context, orderID uuid.UUID, userID uuid.UUID, code string, orderAmount int64) (int64, error) {
	const op = "promocode.service.Apply"

	discount, err := database.Transaction(ctx, s.txManager, func(ctx context.Context) (int64, error) {
		promocode, err := s.promocodeRepository.GetByCodeForUpdate(ctx, normalizeCode(code), repository.GetPromocodeFilter{
			IncludeDeleted: false,
		})
		if repository.IsRecordNotFound(err) {
			return 0, apperror.ErrPromocodeNotFound
		}
		if err != nil {
			return 0, err
		}

		discount, err := s.validateAndCalculate(ctx, userID, promocode, orderAmount)
		if err != nil {
			return 0, err
		}

		usage := &models.UserPromocodeUsage{
			UserID:      userID,
			PromocodeID: promocode.ID,
			OrderID:     orderID,
		}
		if err := s.userPromocodeUsageRepository.Create(ctx, usage); err != nil {
			return 0, err
		}

		if err := s.promocodeRepository.IncrementUsedCount(ctx, promocode.ID); err != nil {
			return 0, err
		}

		return discount, nil
	})

	if err != nil {
		return 0, apperror.Wrap(op, err)
	}

	return discount, nil
}

func (s *promocodeService) Rollback(ctx context.Context, code string, orderID uuid.UUID) error {
	const op = "promocode.service.Rollback"

	err := s.txManager.Wrap(ctx, func(ctx context.Context) error {
		promocode, err := s.promocodeRepository.GetByCodeForUpdate(ctx, normalizeCode(code), repository.GetPromocodeFilter{
			IncludeDeleted: true,
		})
		if err != nil {
			if repository.IsRecordNotFound(err) {
				return nil
			}
			return err
		}

		if err := s.userPromocodeUsageRepository.DeleteByOrderAndPromocode(ctx, orderID, promocode.ID); err != nil {
			if repository.IsRecordNotFound(err) {
				return nil
			}
			return err
		}

		if err := s.promocodeRepository.DecrementUsedCount(ctx, promocode.ID); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}
