package testutils

import (
	"context"

	databaseMocks "go-shop-backend/pkg/database/mocks"

	"github.com/stretchr/testify/mock"
)

func ExpectTransaction(ctx context.Context, txManager *databaseMocks.MockTxManager) *mock.Call {
	return txManager.EXPECT().Wrap(ctx, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()
}
