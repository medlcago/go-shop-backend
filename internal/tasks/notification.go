package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

// ErrEmailConfirmationNotQueued indicates that no enqueue was attempted.
var ErrEmailConfirmationNotQueued = errors.New("email confirmation task was not queued")

type NotificationTask interface {
	SendEmailConfirmationCode(ctx context.Context, payload SendEmailConfirmationCodePayload) error
}

type SendEmailConfirmationCodePayload struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type notificationTask struct {
	client *asynq.Client
}

func (n *notificationTask) SendEmailConfirmationCode(ctx context.Context, payload SendEmailConfirmationCodePayload) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %w", ErrEmailConfirmationNotQueued, err)
	}

	task, err := newSendEmailConfirmationCodeTask(payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrEmailConfirmationNotQueued, err)
	}

	_, err = n.client.EnqueueContext(ctx, task)
	if err == nil || errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	if ctx.Err() != nil {
		return err
	}

	// A lost Redis response can leave the task queued. Reuse its ID on retry.
	_, retryErr := n.client.EnqueueContext(ctx, task)
	if retryErr == nil || errors.Is(retryErr, asynq.ErrTaskIDConflict) {
		return nil
	}
	return errors.Join(err, retryErr)
}

func newSendEmailConfirmationCodeTask(payload SendEmailConfirmationCodePayload) (*asynq.Task, error) {
	data, err := json.Marshal(payload)

	if err != nil {
		return nil, err
	}

	return asynq.NewTask(
		TypeSendEmailConfirmationCode,
		data,
		asynq.MaxRetry(3),
		asynq.TaskID(uuid.NewString()),
		asynq.Retention(time.Minute),
	), nil
}
