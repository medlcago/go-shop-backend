package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DiscountType string

const (
	DiscountPercentage DiscountType = "percentage"
	DiscountFixed      DiscountType = "fixed"
)

type Promocode struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Code           string         `gorm:"uniqueIndex:idx_promocodes_code_unique;size:64;not null"`
	DiscountType   DiscountType   `gorm:"type:discount_type;not null"`
	DiscountValue  int64          `gorm:"not null;check:discount_value > 0"`
	MaxDiscount    *int64         `gorm:"check:max_discount > 0"`
	MinOrderAmount int64          `gorm:"default:0;not null;check:min_order_amount >= 0"`
	MaxUses        int            `gorm:"default:0;not null;check:max_uses >= 0"`
	UsedCount      int            `gorm:"default:0;not null;check:used_count >= 0"`
	IsActive       bool           `gorm:"default:true;not null"`
	ExpiresAt      *time.Time     `gorm:"type:timestamptz"`
	CreatedAt      time.Time      `gorm:"type:timestamptz;default:now();not null"`
	UpdatedAt      time.Time      `gorm:"type:timestamptz;default:now();not null"`
	DeletedAt      gorm.DeletedAt `gorm:"type:timestamptz;index:idx_promocodes_deleted_at"`
}

type UserPromocodeUsage struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_user_promocode_usages_user_unique,where:deleted_at IS NULL"`
	PromocodeID uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_user_promocode_usages_user_unique,where:deleted_at IS NULL"`
	OrderID     uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_user_promocode_usages_order_unique,where:deleted_at IS NULL"`
	CreatedAt   time.Time      `gorm:"type:timestamptz;default:now();not null"`
	UpdatedAt   time.Time      `gorm:"type:timestamptz;default:now();not null"`
	DeletedAt   gorm.DeletedAt `gorm:"type:timestamptz;index:idx_user_promocode_usages_deleted_at"`

	Promocode Promocode `gorm:"foreignKey:PromocodeID;constraint:OnDelete:RESTRICT"`
}
