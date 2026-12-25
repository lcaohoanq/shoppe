package category

import (
	"context"

	"github.com/lcaohoanq/shoppe/backend/internal/database/db"
)

type repository struct{ q *db.Queries }

func NewRepository(q *db.Queries) Repository { return &repository{q} }

func (r *repository) Categories(ctx context.Context) (List, error) { return r.q.Categories(ctx) }
