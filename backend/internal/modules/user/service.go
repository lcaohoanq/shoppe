package user

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo Repository
	dir  string
}

func NewService(repo Repository, dir string) *Service { return &Service{repo, dir} }

func (s *Service) Profile(ctx context.Context, id int64) (json.RawMessage, error) {
	return s.repo.Profile(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, u profileUpdate) error {
	return s.repo.Update(ctx, id, u)
}

func (s *Service) Password(ctx context.Context, id int64, in passwordChange) error {
	old, err := s.repo.PasswordHash(ctx, id)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(old), []byte(in.Password)) != nil {
		return ErrIncorrect
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.New), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.ReplacePassword(ctx, id, old, string(hash))
}

func (s *Service) Avatar(ctx context.Context, id int64, b []byte, format string) (string, error) {
	name := rand.Text() + "." + format
	path := filepath.Join(s.dir, name)
	if err := os.MkdirAll(s.dir, 0750); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, b, 0600); err != nil {
		os.Remove(path)
		return "", err
	}
	if err := s.repo.SetAvatar(ctx, id, name); err != nil {
		os.Remove(path)
		return "", err
	}
	return name, nil
}
