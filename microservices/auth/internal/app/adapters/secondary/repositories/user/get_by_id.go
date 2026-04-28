package user

import (
	appErr "Hog-auth/internal/app/application/errors"
	"Hog-auth/internal/app/domain/entities"
	"Hog-auth/internal/app/domain/types"
	"Hog-auth/internal/app/domain/vo"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (repo *Repository) GetById(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	const query = `
		SELECT u.id, u.user_type,
		       c.id, c.user_id, c.credential_type, c.credential, c.created_at
		FROM users u
		JOIN user_credentials c ON c.user_id = u.id
		WHERE u.id = $1
		LIMIT 1`

	var (
		userID        uuid.UUID
		userTypeVal   string
		credID        uuid.UUID
		credUserID    uuid.UUID
		credTypeStr   string
		credValue     string
		credCreatedAt time.Time
	)
	
	if err := repo.db.QueryRow(ctx, query, id).Scan(
		&userID,
		&userTypeVal,
		&credID,
		&credUserID,
		&credTypeStr,
		&credValue,
		&credCreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user repository: %w", appErr.NotFound)
		}
		return nil, fmt.Errorf("user repository: get by id: %w", err)
	}

	credType, err := types.ToCredentialType(credTypeStr)
	if err != nil {
		return nil, fmt.Errorf("user repository: parse credential type: %w", err)
	}

	userType, err := vo.NewUserType(userTypeVal)
	if err != nil {
		return nil, fmt.Errorf("user repository: parse user type: %w", err)
	}

	cred, err := entities.NewUserCredential(credID, credUserID, credType, credValue, credCreatedAt)
	if err != nil {
		return nil, fmt.Errorf("user repository: build credential entity: %w", err)
	}

	user, err := entities.NewUser(userID, userType, cred)
	if err != nil {
		return nil, fmt.Errorf("user repository: build user entity: %w", err)
	}

	return user, nil
}
