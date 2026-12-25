package order

import (
	"context"
	"encoding/json"
	"errors"
)

var (
	insufficient = errors.New("Insufficient stock")
	changed      = errors.New("Cart quantity changed")
	missing      = errors.New("Item no longer in cart")
)

type Repository interface {
	History(context.Context, int64, int) ([]json.RawMessage, error)
	Checkout(context.Context, func(Transaction) error) error
}

type Transaction interface {
	Create(context.Context, int64) (int64, error)
	Product(context.Context, int64) (productStock, error)
	CartQuantity(context.Context, int64, int64) (int64, error)
	Record(context.Context, int64, line, productStock) error
	ReduceCart(context.Context, int64, int64, int64) error
	Purchases(context.Context, int64, int64) ([]json.RawMessage, error)
}
