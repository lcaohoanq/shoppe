package auth

import (
	"github.com/golang-jwt/jwt/v5"
)

type claims struct {
	UserID    int64
	SessionID int64
	jwt.RegisteredClaims
}
