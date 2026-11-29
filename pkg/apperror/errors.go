package apperror

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

var (
	ErrUserNotFound       = New(http.StatusNotFound, "user not found")
	ErrUserProfileDeleted = New(http.StatusForbidden, "account has been deleted, contact support")
	ErrEmailTaken         = New(http.StatusConflict, "email already in use")

	ErrInvalidCredentials      = New(http.StatusUnauthorized, "invalid credentials")
	ErrInvalidSessionID        = New(http.StatusUnauthorized, "invalid or missing session id")
	ErrInvalidPasskeySessionID = New(http.StatusUnauthorized, "invalid or missing passkey session id")
	ErrForbidden               = New(http.StatusForbidden, "forbidden")
	ErrInvalidToken            = New(http.StatusUnauthorized, "invalid token")
	ErrInvalidTokenType        = New(http.StatusUnauthorized, "invalid token type")

	ErrInvalidFileType     = New(http.StatusBadRequest, "invalid file type")
	ErrInvalidUploadID     = New(http.StatusBadRequest, "invalid upload id")
	ErrInvalidEntityID     = New(http.StatusBadRequest, "invalid entity id")
	ErrInvalidEntityType   = New(http.StatusBadRequest, "invalid entity type")
	ErrInvalidPurpose      = New(http.StatusBadRequest, "invalid purpose")
	ErrFileAlreadyUploaded = New(http.StatusConflict, "file already uploaded")
	ErrInvalidFileSize     = New(http.StatusBadRequest, "invalid file size")
	ErrFileNotFound        = New(http.StatusNotFound, "file not found")
	ErrInvalidChecksum     = New(http.StatusBadRequest, "invalid checksum")

	ErrProductNotFound           = New(http.StatusNotFound, "product not found")
	ErrProductImageLimitExceeded = New(http.StatusBadRequest, "product image limit exceeded")
	ErrProductNotActive          = New(http.StatusBadRequest, "product is not active")
	ErrItemNotFound              = New(http.StatusNotFound, "item not found in this order")
	ErrStockLessThanReserved     = New(http.StatusBadRequest, "stock cannot be less than reserved quantity")

	ErrInvalidQuantity    = New(http.StatusBadRequest, "quantity must be greater than zero")
	ErrInsufficientStock  = New(http.StatusBadRequest, "insufficient product stock")
	ErrInconsistentStock  = New(http.StatusBadRequest, "inconsistent product stock")
	ErrInvalidOrderStatus = New(http.StatusConflict, "order status does not allow this action")
	ErrEmptyOrder         = New(http.StatusBadRequest, "order is empty")
	ErrOrderNotFound      = New(http.StatusNotFound, "order not found")
	ErrOrderExpired       = New(http.StatusForbidden, "order is expired")

	ErrInvalidPaymentAmount  = New(http.StatusBadRequest, "payment amount must be positive")
	ErrPaymentAlreadyCreated = New(http.StatusConflict, "payment already created for this order")
	ErrPaymentMethodNotFound = New(http.StatusNotFound, "payment method not found")

	Err2FAAlreadyEnabled = New(http.StatusConflict, "2FA is already enabled; disable it first to reconfigure")
	Err2FANotEnabled     = New(http.StatusBadRequest, "2FA is not enabled")
	Err2FANotInitialized = New(http.StatusBadRequest, "2FA is not initialized")
	ErrInvalid2FACode    = New(http.StatusUnauthorized, "invalid 2FA code")
	Err2FACodeRequired   = New(http.StatusUnauthorized, "2FA code is required")

	ErrWishlistNotFound         = New(http.StatusNotFound, "wishlist not found or is private")
	ErrWishlistItemNotFound     = New(http.StatusNotFound, "wishlist item not found")
	ErrProductAlreadyInWishlist = New(http.StatusConflict, "product already in wishlist")

	ErrEmailConfirmationCodeAlreadySent = New(http.StatusTooManyRequests, "email confirmation code already sent, please wait before requesting a new one")
	ErrInvalidCode                      = New(http.StatusBadRequest, "invalid code")
	ErrEmailAlreadyConfirmed            = New(http.StatusConflict, "email already confirmed")

	ErrAddressNotFound = New(http.StatusNotFound, "address not found")

	ErrPromocodeNotFound           = New(http.StatusNotFound, "promocode not found")
	ErrPromocodeExpired            = New(http.StatusBadRequest, "promocode expired")
	ErrPromocodeInactive           = New(http.StatusConflict, "promocode is inactive")
	ErrPromocodeUsageLimitExceeded = New(http.StatusBadRequest, "promocode usage limit exceeded")
	ErrOrderAmountBelowMinimum     = New(http.StatusBadRequest, "order amount below minimum for promocode")
	ErrPromocodeNoDiscount         = New(http.StatusBadRequest, "promocode does not reduce the order amount")
	ErrPromocodeAlreadyUsed        = New(http.StatusBadRequest, "promocode already used by user")
)

type AppError struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Err     error          `json:"-"`
	Details map[string]any `json:"details,omitempty"`
}

func New(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s (code=%d): %v", e.Message, e.Code, e.Err)
	}

	return fmt.Sprintf("%s (code=%d)", e.Message, e.Code)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) HttpStatusCode() int {
	return e.Code
}

type UnavailableItem struct {
	ID           uuid.UUID `json:"id"`
	ProductID    uuid.UUID `json:"product_id"`
	RequestedQty int       `json:"requested_qty"`
	AvailableQty int       `json:"available_qty"`
	Action       string    `json:"action"`
	Reason       string    `json:"reason"`
}

var (
	errUnavailableItems = errors.New("unavailable items")
)

func UnavailableItemsError(unavailableItems []UnavailableItem) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: errUnavailableItems.Error(),
		Err:     errUnavailableItems,
		Details: map[string]any{
			"unavailable_items": unavailableItems,
		},
	}
}

func GetUnavailableItemsFromError(err error) ([]UnavailableItem, bool) {
	if appErr, ok := errors.AsType[*AppError](err); ok && errors.Is(appErr, errUnavailableItems) {
		if appErr.Details == nil {
			return nil, false
		}

		itemsRaw, exists := appErr.Details["unavailable_items"]
		if !exists {
			return nil, false
		}

		items, ok := itemsRaw.([]UnavailableItem)
		return items, ok
	}

	return nil, false
}
