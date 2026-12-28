package upload

import (
	"context"

	"github.com/google/uuid"
)

type Handler interface {
	CheckAccess(ctx context.Context, entityType string, entityID uuid.UUID) error
}
