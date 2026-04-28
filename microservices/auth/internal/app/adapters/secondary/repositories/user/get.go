package user

import (
	"Hog-auth/internal/app/domain/entities"
	"Hog-auth/internal/app/domain/pagination"
	"Hog-auth/internal/app/domain/types"
	"Hog-auth/internal/app/domain/vo"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Get возвращает страницу пользователей с keyset-пагинацией.
//
// Один SQL-запрос делает три вещи одновременно:
//  1. Keyset-фильтрация: WHERE u.id > $cursor — идёт по PK-индексу, O(log n).
//  2. LATERAL JOIN: для каждого пользователя берёт ровно один credential (первый по created_at),
//     не раздувая результат при наличии нескольких кредов.
//  3. CROSS JOIN (SELECT COUNT(*) FROM users): считает общее кол-во пользователей за один проход
//     по PK-индексу и прикрепляет это значение к каждой строке результата.
//
// Почему не OFFSET:
//
//	OFFSET = X заставляет Postgres пройти X строк и выбросить их.
//	При X = 100 000 это O(n). Keyset идёт от курсора через индекс — всегда O(log n + limit).
//
// Трюк N+1:
//
//	Запрашиваем page.Limit+1 строк. Если вернулось ровно N+1 — есть следующая страница.
//	В ответ включаем только N строк, а NextCursor = ID последней из них.
func (repo *Repository) Get(ctx context.Context, page pagination.KeysetPage) (*pagination.KeysetResult[entities.User], error) {
	// CROSS JOIN (SELECT COUNT(*) FROM users) — агрегат из одной строки,
	// вычисляется один раз и присоединяется к каждой строке.
	// COUNT(*) по первичному ключу — index-only scan, очень дёшево.
	const baseQuery = `
		SELECT u.id, u.user_type,
		       c.id, c.user_id, c.credential_type, c.credential, c.created_at,
		       t.total
		FROM users u
		JOIN LATERAL (
			SELECT id, user_id, credential_type, credential, created_at
			FROM user_credentials
			WHERE user_id = u.id
			ORDER BY created_at
			LIMIT 1
		) c ON true
		CROSS JOIN (SELECT COUNT(*) AS total FROM users) t`

	fetchLimit := page.Limit + 1

	var (
		query string
		args  []any
	)

	if page.AfterID != nil {
		query = baseQuery + "\n\t\tWHERE u.id > $1\n\t\tORDER BY u.id\n\t\tLIMIT $2"
		args = []any{*page.AfterID, fetchLimit}
	} else {
		query = baseQuery + "\n\t\tORDER BY u.id\n\t\tLIMIT $1"
		args = []any{fetchLimit}
	}

	rows, err := repo.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("user repository: get: %w", err)
	}
	defer rows.Close()

	users := make([]entities.User, 0, page.Limit)
	var total int64

	for rows.Next() {
		var (
			userID        uuid.UUID
			userTypeVal   string
			credID        uuid.UUID
			credUserID    uuid.UUID
			credTypeStr   string
			credValue     string
			credCreatedAt time.Time
		)

		if err := rows.Scan(
			&userID, &userTypeVal,
			&credID, &credUserID, &credTypeStr, &credValue, &credCreatedAt,
			&total,
		); err != nil {
			return nil, fmt.Errorf("user repository: get: scan: %w", err)
		}

		credType, err := types.ToCredentialType(credTypeStr)
		if err != nil {
			return nil, fmt.Errorf("user repository: get: parse credential type: %w", err)
		}

		userType, err := vo.NewUserType(userTypeVal)
		if err != nil {
			return nil, fmt.Errorf("user repository: get: parse user type: %w", err)
		}

		cred, err := entities.NewUserCredential(credID, credUserID, credType, credValue, credCreatedAt)
		if err != nil {
			return nil, fmt.Errorf("user repository: get: build credential: %w", err)
		}

		u, err := entities.NewUser(userID, userType, cred)
		if err != nil {
			return nil, fmt.Errorf("user repository: get: build user: %w", err)
		}

		users = append(users, *u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("user repository: get: iterate: %w", err)
	}

	result := &pagination.KeysetResult[entities.User]{
		Items: users,
		Total: total,
	}

	if len(users) > page.Limit {
		result.Items = users[:page.Limit]
		nextID := users[page.Limit-1].ID()
		result.NextCursor = &nextID
	}

	return result, nil
}
