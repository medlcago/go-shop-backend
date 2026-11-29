package operations

import (
	"context"
	"fmt"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/notification"
	tmpl "go-shop-backend/pkg/template"
)

type SendEmailConfirmationCodeRequest struct {
	To      string               `json:"to"`
	Code    string               `json:"code"`
	Channel notification.Channel `json:"channel"`
}

type NotificationService interface {
	SendEmailConfirmationCode(ctx context.Context, req SendEmailConfirmationCodeRequest) error
}

type notificationService struct {
	registry        notification.Registry
	templateManager tmpl.Manager
}

func NewNotificationService(
	registry notification.Registry,
	templateManager tmpl.Manager,
) *notificationService {
	return &notificationService{
		registry:        registry,
		templateManager: templateManager,
	}
}

func (n *notificationService) SendEmailConfirmationCode(ctx context.Context, req SendEmailConfirmationCodeRequest) error {
	const op = "notificationService.SendEmailConfirmationCode"

	if req.To == "" {
		return apperror.Wrap(op, fmt.Errorf("to is empty"))
	}

	sender, err := n.registry.Get(req.Channel)
	if err != nil {
		return apperror.Wrap(op, err)
	}

	data := map[string]string{
		"Code": req.Code,
	}

	htmlBody, err := n.templateManager.Render("email_confirmation_code.gohtml", data)
	if err != nil {
		return apperror.Wrap(op, err)
	}

	textBody := fmt.Sprintf("Код подтверждения адреса электронной почты: %s", req.Code)
	subject := fmt.Sprintf("Ваш код - %s", req.Code)

	nt := notification.Notification{
		To:       req.To,
		Subject:  subject,
		HTMLBody: htmlBody,
		TextBody: textBody,
	}

	if err := sender.Send(ctx, nt); err != nil {
		return apperror.Wrap(op, err)
	}

	return nil
}
