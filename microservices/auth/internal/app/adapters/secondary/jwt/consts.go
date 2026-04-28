package jwt

import "time"

const (
	ExpireRefreshToken = time.Hour * 24
	ExpireAccessToken  = time.Minute * 15

	AccessToken  = "access_token"
	RefreshToken = "refresh_token"
)
