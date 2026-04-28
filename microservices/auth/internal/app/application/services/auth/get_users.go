package auth

import (
	"Hog-auth/internal/app/application/dto"
	"Hog-auth/internal/app/domain/pagination"
	"context"
	"fmt"
)

func (s *Service) GetUsers(ctx context.Context, page pagination.KeysetPage) (*pagination.KeysetResult[dto.UserListItem], error) {
	entityPage, err := s.userRepo.Get(ctx, page)
	if err != nil {
		return nil, fmt.Errorf("auth service: get users: %w", err)
	}

	items := make([]dto.UserListItem, 0, len(entityPage.Items))
	for _, u := range entityPage.Items {
		// Берём первый кредентиал (LATERAL JOIN в репозитории гарантирует ровно один).
		creds := u.Credentials()
		if len(creds) == 0 {
			continue
		}
		c := creds[0]
		items = append(items, dto.UserListItem{
			ID:             u.ID(),
			UserType:       u.UserType().Value(),
			Credential:     c.Credential(),
			CredentialType: c.CredentialType().String(),
		})
	}

	return &pagination.KeysetResult[dto.UserListItem]{
		Items:      items,
		NextCursor: entityPage.NextCursor,
		Total:      entityPage.Total,
	}, nil
}
