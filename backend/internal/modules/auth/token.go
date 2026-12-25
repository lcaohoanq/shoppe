package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

func (s *Service) issue(session middleware.Session) (response, error) {
	exp := time.Now().Add(15 * time.Minute)
	c := claims{session.UserID, session.ID, jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(exp)}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.key)
	return response{Access: token, Expires: exp}, err
}

func (s *Service) parse(raw string) (middleware.Session, error) {
	var c claims
	_, err := jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) { return s.key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if errors.Is(err, jwt.ErrTokenExpired) {
		return middleware.Session{}, middleware.ErrExpired
	}
	if err != nil {
		return middleware.Session{}, middleware.ErrInvalid
	}
	return middleware.Session{UserID: c.UserID, ID: c.SessionID}, nil
}
