package upload

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"go-shop-backend/internal/dto"
	"go-shop-backend/pkg/apperror"
)

func validateSignURLRequest(req dto.GeneratePresignedURLRequest, policy Policy) error {
	const op = "upload.validateSignURLRequest"

	digest, err := base64.StdEncoding.DecodeString(req.ChecksumSHA256)
	if err != nil || len(digest) != sha256.Size {
		return apperror.Wrap(op, apperror.ErrInvalidChecksum)
	}

	file := File{
		Size:        req.Size,
		ContentType: req.ContentType,
	}
	if err := policy.Validate(file); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}

func (m *uploadManager) detectContentType(ctx context.Context, objectKey string) (string, error) {
	const op = "uploadManager.detectContentType"

	file, err := m.storage.Get(ctx, objectKey)
	if err != nil {
		return "", apperror.Wrap(op, err)
	}
	defer func() {
		_ = file.Close()
	}()

	ct, err := m.ctDetector.Detect(file)
	if err != nil {
		return "", apperror.Wrap(op, err)
	}

	return ct, nil
}
