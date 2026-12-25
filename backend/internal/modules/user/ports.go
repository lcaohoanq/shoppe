package user

import (
	"context"
	"encoding/json"
	"errors"
)

var (
	ErrDuplicate = errors.New("Email already registered")
	ErrUnknown   = errors.New("unknown account")
	ErrIncorrect = errors.New("Incorrect password")
	ErrChanged   = errors.New("Password already changed")
)

type Repository interface {
	Create(context.Context, string, string) (int64, error)
	Account(context.Context, string) (Account, error)
	Profile(context.Context, int64) (json.RawMessage, error)
	Update(context.Context, int64, profileUpdate) error
	PasswordHash(context.Context, int64) (string, error)
	ReplacePassword(context.Context, int64, string, string) error
	SetAvatar(context.Context, int64, string) error
}
