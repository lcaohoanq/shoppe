package auth

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/lcaohoanq/shoppe/backend/internal/modules/user"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

var (
	ErrCredentials = errors.New("Invalid credentials")
	ErrRefresh     = errors.New("Invalid refresh token")
)

type Accounts interface {
	Create(context.Context, string, string) (int64, error)
	Account(context.Context, string) (user.Account, error)
	Profile(context.Context, int64) (json.RawMessage, error)
}

type Repository interface {
	Start(context.Context, int64, []byte, time.Time, string) (int64, error)
	Lookup(context.Context, []byte) (middleware.Session, error)
	Active(context.Context, middleware.Session) (bool, error)
	End(context.Context, int64) error
}
