package order

import (
	"context"
	"encoding/json"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo} }

func (s *Service) History(ctx context.Context, uid int64, status int) ([]json.RawMessage, error) {
	return s.repo.History(ctx, uid, status)
}

func (s *Service) Buy(ctx context.Context, uid int64, items []line) ([]json.RawMessage, error) {
	var data []json.RawMessage
	err := s.repo.Checkout(ctx, func(tx Transaction) error {
		oid, err := tx.Create(ctx, uid)
		if err != nil {
			return err
		}
		for _, item := range items {
			p, err := tx.Product(ctx, item.id)
			if err != nil {
				return err
			}
			if p.quantity < item.qty {
				return insufficient
			}
			qty, err := tx.CartQuantity(ctx, uid, item.id)
			if err != nil {
				return err
			}
			if qty < item.qty {
				return changed
			}
			if err := tx.Record(ctx, oid, item, p); err != nil {
				return err
			}
			if err := tx.ReduceCart(ctx, uid, item.id, qty-item.qty); err != nil {
				return err
			}
		}
		data, err = tx.Purchases(ctx, uid, oid)
		return err
	})
	return data, err
}
