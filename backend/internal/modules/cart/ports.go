package cart

import (
	"context"
	"encoding/json"
	"errors"
)

var (
	stockError = errors.New("Insufficient stock")
	ErrMissing = errors.New("Product or cart item not found")
)

type History interface {
	History(context.Context, int64, int) ([]json.RawMessage, error)
}

type Repository interface {
	Items(context.Context, int64) ([]json.RawMessage, error)
	Change(context.Context, func(Transaction) error) error
	Remove(context.Context, int64, []int64) (int64, error)
}

type Transaction interface {
	Stock(context.Context, int64) (int32, error)
	Add(context.Context, mutation, int32) (int64, error)
	Update(context.Context, mutation) (int64, error)
	Item(context.Context, int64, int64) (json.RawMessage, error)
}
