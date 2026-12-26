package service

import (
	"context"
	"fmt"
	"time"

	"go-shop-backend/internal/dto"
	"go-shop-backend/internal/models"
	"go-shop-backend/internal/repository"
	"go-shop-backend/pkg/apperror"
	"go-shop-backend/pkg/token"

	"github.com/google/uuid"
)

func (u *userService) RefreshToken(ctx context.Context, tokenString string) (*dto.UserTokenResponse, error) {
	const op = "userService.RefreshToken"

	claims, err := u.tokenManager.ValidateToken(tokenString)
	if err != nil {
		if token.IsErrInvalidToken(err) {
			return nil, apperror.Wrap(op, apperror.ErrInvalidToken)
		}

		return nil, apperror.Wrap(op, err)
	}

	if claims.TokenType != token.RefreshTokenType {
		return nil, apperror.Wrap(op, apperror.ErrInvalidTokenType)
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, apperror.Wrap(op, apperror.ErrInvalidToken)
	}

	user, err := u.getUserByID(ctx, userID, repository.GetUserFilter{IncludeDeleted: true})
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	if user.DeletedAt.Valid {
		return nil, apperror.Wrap(op, apperror.ErrUserProfileDeleted)
	}

	if err := u.revokeToken(ctx, claims.ID, claims.TokenType, claims.ExpiresAt.Time); err != nil {
		return nil, apperror.Wrap(op, err)
	}

	response, err := u.buildUserTokenResponse(user)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return response, nil
}

func (u *userService) buildUserTokenResponse(user *models.User) (*dto.UserTokenResponse, error) {
	const op = "userService.buildUserTokenResponse"

	tokens, err := u.createTokens(user)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	userResp, err := u.mapUser(user)
	if err != nil {
		return nil, apperror.Wrap(op, err)
	}

	return &dto.UserTokenResponse{
		TokenResponse: tokens,
		User:          userResp,
	}, nil
}

func (u *userService) createTokens(user *models.User) (*dto.TokenResponse, error) {
	const (
		op        = "userService.createTokens"
		tokenType = "Bearer"
	)

	payload := token.Payload{
		UserID:         user.ID.String(),
		UserRole:       string(user.Role),
		TwoFAEnabled:   user.TwoFAEnabled,
		EmailConfirmed: user.EmailConfirmed(),
	}

	accessToken, accessClaims, err := u.tokenManager.GenerateAccessToken(payload)
	if err != nil {
		return nil, apperror.Wrap(op, fmt.Errorf("failed to generate access token: %w", err))
	}

	refreshToken, refreshClaims, err := u.tokenManager.GenerateRefreshToken(payload)
	if err != nil {
		return nil, apperror.Wrap(op, fmt.Errorf("failed to generate refresh token: %w", err))
	}

	return &dto.TokenResponse{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessClaims.ExpiresAt.Time.Unix(),
		RefreshTokenExpiresAt: refreshClaims.ExpiresAt.Time.Unix(),
		TokenType:             tokenType,
	}, nil
}

func (u *userService) revokeToken(ctx context.Context, tokenID string, tokenType string, expiresAt time.Time) error {
	const op = "userService.revokeToken"

	ok, err := u.tokenRevocationRepo.Revoke(ctx, tokenID, tokenType, expiresAt)
	if err != nil {
		return apperror.Wrap(op, err)
	}
	if !ok {
		return apperror.Wrap(op, apperror.ErrInvalidToken)
	}

	return nil
}
