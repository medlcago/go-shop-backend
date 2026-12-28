package upload

import (
	"go-shop-backend/internal/dto"
	"go-shop-backend/pkg/apperror"

	"github.com/google/uuid"
)

func metadataFor(req dto.GeneratePresignedURLRequest, uploadID uuid.UUID) map[string]string {
	return map[string]string{
		"Upload-Id":   uploadID.String(),
		"Entity-Type": req.Entity.Type,
		"Entity-Id":   req.Entity.ID.String(),
		"Purpose":     req.Purpose,
	}
}

func validateMetadata(req dto.AttachFileRequest, metadata map[string]string) error {
	const op = "upload.validateMetadata"

	if metadata["Upload-Id"] != req.UploadID.String() {
		return apperror.Wrap(op, apperror.ErrInvalidUploadID)
	}

	if metadata["Entity-Id"] != req.Entity.ID.String() {
		return apperror.Wrap(op, apperror.ErrInvalidEntityID)
	}

	if metadata["Entity-Type"] != req.Entity.Type {
		return apperror.Wrap(op, apperror.ErrInvalidEntityType)
	}

	if metadata["Purpose"] != req.Purpose {
		return apperror.Wrap(op, apperror.ErrInvalidPurpose)
	}

	return nil
}
