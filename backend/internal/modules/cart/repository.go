package cart

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lcaohoanq/shoppe/backend/internal/database/db"
)

type repository struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func NewRepository(pool *pgxpool.Pool) Repository { return &repository{pool, db.New(pool)} }

func (r *repository) Items(ctx context.Context, uid int64) ([]json.RawMessage, error) {
	return r.q.CartItems(ctx, db.CartItemsParams{UserID: uid})
}

func (r *repository) Remove(ctx context.Context, uid int64, ids []int64) (int64, error) {
	return r.q.RemoveItems(ctx, db.RemoveItemsParams{UserID: uid, Ids: ids})
}

type transaction struct{ q *db.Queries }

func (r *repository) Change(ctx context.Context, fn func(Transaction) error) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error { return fn(transaction{r.q.WithTx(tx)}) })
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMissing
	}
	return err
}

func (t transaction) Stock(ctx context.Context, id int64) (int32, error) {
	return t.q.LockStock(ctx, id)
}

func (t transaction) Add(ctx context.Context, m mutation, stock int32) (int64, error) {
	return t.q.AddItem(ctx, db.AddItemParams{UserID: m.userID, ProductID: m.productID, Quantity: m.quantity, Stock: stock})
}

func (t transaction) Update(ctx context.Context, m mutation) (int64, error) {
	return t.q.UpdateItem(ctx, db.UpdateItemParams{UserID: m.userID, ProductID: m.productID, Quantity: m.quantity})
}

func (t transaction) Item(ctx context.Context, uid, id int64) (json.RawMessage, error) {
	items, err := t.q.CartItems(ctx, db.CartItemsParams{UserID: uid, ProductID: id})
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrMissing
	}
	return items[0], nil
}
