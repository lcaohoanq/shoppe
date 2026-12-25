package product

import (
	"context"
	"encoding/json"
	"errors"
)

var ErrNotFound = errors.New("Product not found")

type Repository interface {
	Product(context.Context, int64) (json.RawMessage, error)
	Search(context.Context, filters) (json.RawMessage, int64, error)
}
