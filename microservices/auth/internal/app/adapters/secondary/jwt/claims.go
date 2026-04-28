package jwt

import (
	"Hog-auth/internal/app/domain/vo"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserId uuid.UUID
	Role   vo.UserType
	jwt.RegisteredClaims
}

func NewClaims(userId uuid.UUID, role vo.UserType, ttl time.Duration) Claims {
	return Claims{
		UserId: userId,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "hog-auth",
			Subject:   userId.String(),
			ID:        uuid.New().String(),
		},
	}
}
