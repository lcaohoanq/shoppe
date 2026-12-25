package order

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

func (r *repository) History(ctx context.Context, uid int64, status int) ([]json.RawMessage, error) {
	return r.q.History(ctx, db.HistoryParams{UserID: uid, Status: int16(status)})
}

type transaction struct{ q *db.Queries }

func (r *repository) Checkout(ctx context.Context, fn func(Transaction) error) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error { return fn(transaction{r.q.WithTx(tx)}) })
	if errors.Is(err, pgx.ErrNoRows) {
		return missing
	}
	return err
}

func (t transaction) Create(ctx context.Context, uid int64) (int64, error) {
	return t.q.CreateOrder(ctx, uid)
}

func (t transaction) Product(ctx context.Context, id int64) (productStock, error) {
	row, err := t.q.LockProduct(ctx, id)
	return productStock{int64(row.Quantity), row.Price, row.PriceBeforeDiscount}, err
}

func (t transaction) CartQuantity(ctx context.Context, uid, id int64) (int64, error) {
	n, err := t.q.LockCart(ctx, db.LockCartParams{UserID: uid, ProductID: id})
	return int64(n), err
}

func (t transaction) Record(ctx context.Context, oid int64, item line, p productStock) error {
	err := t.q.Snapshot(ctx, db.SnapshotParams{OrderID: oid, ProductID: item.id, Quantity: int32(item.qty), Price: p.price, PriceBeforeDiscount: p.original})
	if err != nil {
		return err
	}
	return t.q.Sell(ctx, db.SellParams{ID: item.id, Amount: int32(item.qty)})
}

func (t transaction) ReduceCart(ctx context.Context, uid, id, remaining int64) error {
	if remaining == 0 {
		return t.q.RemovePurchased(ctx, db.RemovePurchasedParams{UserID: uid, ProductID: id})
	}
	_, err := t.q.UpdateItem(ctx, db.UpdateItemParams{UserID: uid, ProductID: id, Quantity: int32(remaining)})
	return err
}

func (t transaction) Purchases(ctx context.Context, uid, oid int64) ([]json.RawMessage, error) {
	return t.q.History(ctx, db.HistoryParams{UserID: uid, OrderID: oid})
}
