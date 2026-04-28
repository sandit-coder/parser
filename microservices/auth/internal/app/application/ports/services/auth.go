package services

import (
	"Hog-auth/internal/app/application/dto"
	"Hog-auth/internal/app/domain/pagination"
	"context"

	"github.com/google/uuid"
)

type Auth interface {
	Login(ctx context.Context, loginDto *dto.Login) error
	Verify(ctx context.Context, verificationDto *dto.Verify) (uuid.UUID, *dto.Tokens, error)
	Logout(ctx context.Context, refreshToken string) error
	Refresh(ctx context.Context, refreshToken string) (string, error)
	OauthCallback(ctx context.Context, oathCallback *dto.OauthCallback) (*dto.Tokens, error)
	GetUsers(ctx context.Context, page pagination.KeysetPage) (*pagination.KeysetResult[dto.UserListItem], error)
}
