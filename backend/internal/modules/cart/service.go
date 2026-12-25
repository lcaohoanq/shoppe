package cart

import (
	"context"
	"encoding/json"
)

type Service struct {
	repo    Repository
	history History
}

func NewService(repo Repository, history History) *Service { return &Service{repo, history} }

func (s *Service) List(ctx context.Context, uid int64, status int) ([]json.RawMessage, error) {
	if status != -1 {
		return s.history.History(ctx, uid, status)
	}
	return s.repo.Items(ctx, uid)
}

func (s *Service) Remove(ctx context.Context, uid int64, ids []int64) (int64, error) {
	return s.repo.Remove(ctx, uid, ids)
}

func (s *Service) Change(ctx context.Context, m mutation) (json.RawMessage, error) {
	var item json.RawMessage
	err := s.repo.Change(ctx, func(tx Transaction) error {
		stock, err := tx.Stock(ctx, m.productID)
		if err != nil {
			return err
		}
		if m.quantity > stock {
			return stockError
		}
		var affected int64
		if m.add {
			affected, err = tx.Add(ctx, m, stock)
		} else {
			affected, err = tx.Update(ctx, m)
		}
		if err != nil {
			return err
		}
		if affected == 0 {
			if m.add {
				return stockError
			}
			return ErrMissing
		}
		item, err = tx.Item(ctx, m.userID, m.productID)
		return err
	})
	return item, err
}
