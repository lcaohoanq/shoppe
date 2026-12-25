package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/lcaohoanq/shoppe/backend/internal/modules/user"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo     Repository
	accounts Accounts
	key      []byte
}

func NewService(repo Repository, accounts Accounts, key []byte) *Service {
	return &Service{repo, accounts, key}
}

func (s *Service) Login(ctx context.Context, email, password string, create bool) (response, error) {
	var account user.Account
	var err error
	if create {
		hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if e != nil {
			return response{}, e
		}
		account.PasswordHash = string(hash)
		account.ID, err = s.accounts.Create(ctx, email, account.PasswordHash)
	} else {
		account, err = s.accounts.Account(ctx, email)
		if errors.Is(err, user.ErrUnknown) || err == nil && bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(password)) != nil {
			return response{}, ErrCredentials
		}
	}
	if err != nil {
		return response{}, err
	}
	raw := make([]byte, 32)
	rand.Read(raw)
	refresh := base64.RawURLEncoding.EncodeToString(raw)
	digest := sha256.Sum256([]byte(refresh))
	expires := time.Now().Add(30 * 24 * time.Hour)
	sid, err := s.repo.Start(ctx, account.ID, digest[:], expires, account.PasswordHash)
	if err != nil {
		return response{}, err
	}
	profile, err := s.accounts.Profile(ctx, account.ID)
	if err != nil {
		return response{}, err
	}
	out, err := s.issue(middleware.Session{UserID: account.ID, ID: sid})
	out.User = profile
	out.Refresh = refresh
	out.RefreshExpires = &expires
	return out, err
}

func (s *Service) Refresh(ctx context.Context, token string) (response, error) {
	digest := sha256.Sum256([]byte(token))
	session, err := s.repo.Lookup(ctx, digest[:])
	if err != nil {
		return response{}, err
	}
	return s.issue(session)
}

func (s *Service) Logout(ctx context.Context, id int64) error { return s.repo.End(ctx, id) }

func (s *Service) Authenticate(ctx context.Context, raw string) (middleware.Session, error) {
	session, err := s.parse(raw)
	if err != nil {
		return middleware.Session{}, err
	}
	active, err := s.repo.Active(ctx, session)
	if err != nil {
		return middleware.Session{}, err
	}
	if !active {
		return middleware.Session{}, middleware.ErrEnded
	}
	return session, nil
}
