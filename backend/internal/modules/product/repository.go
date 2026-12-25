package product

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/lcaohoanq/shoppe/backend/internal/database/db"
)

type repository struct{ q *db.Queries }

func NewRepository(q *db.Queries) Repository { return &repository{q} }

func (r *repository) Product(ctx context.Context, id int64) (json.RawMessage, error) {
	data, err := r.q.Product(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return data, err
}

func (r *repository) Search(ctx context.Context, f filters) (json.RawMessage, int64, error) {
	row, err := r.q.Search(ctx, db.SearchParams{Search: f.name, MinPrice: f.min, MaxPrice: f.max, Category: f.category, Excluded: f.exclude, Rating: float32(f.rating), SortKey: f.sort, PageLimit: f.limit, PageOffset: (f.page - 1) * f.limit})
	return row.Products, row.Total, err
}
