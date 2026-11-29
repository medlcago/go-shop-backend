package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"go-shop-backend/internal/operations"
	"go-shop-backend/internal/tasks"
	"go-shop-backend/pkg/logger"
	"go-shop-backend/pkg/notification"
	"log/slog"

	"github.com/hibiken/asynq"
)

type NotificationTaskHandler struct {
	notificationService operations.NotificationService
	logger              *slog.Logger
}

func NewNotificationTaskHandler(notificationService operations.NotificationService, logger *slog.Logger) *NotificationTaskHandler {
	logger = logger.With(
		slog.String("handler", "NotificationTaskHandler"),
	)

	return &NotificationTaskHandler{
		notificationService: notificationService,
		logger:              logger,
	}
}

func (h *NotificationTaskHandler) SendEmailConfirmationCode(ctx context.Context, task *asynq.Task) error {
	var payload tasks.SendEmailConfirmationCodePayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}

	if err := h.notificationService.SendEmailConfirmationCode(ctx, operations.SendEmailConfirmationCodeRequest{
		To:      payload.Email,
		Code:    payload.Code,
		Channel: notification.ChannelEmail,
	}); err != nil {
		h.logger.ErrorContext(
			ctx,
			"failed to send email confirmation code",
			logger.Err(err),
		)

		return err
	}

	return nil
}
