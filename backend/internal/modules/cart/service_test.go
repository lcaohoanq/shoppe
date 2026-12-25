package cart

import (
	"context"
	"testing"
)

type cartStub struct {
	Repository
	Transaction
}

func (c cartStub) Change(_ context.Context, fn func(Transaction) error) error { return fn(c) }

func (cartStub) Stock(context.Context, int64) (int32, error) { return 2, nil }

func (cartStub) Add(context.Context, mutation, int32) (int64, error) { return 0, nil }

func (cartStub) Update(context.Context, mutation) (int64, error) { return 0, nil }

func TestStockAndMissingItem(t *testing.T) {
	service := NewService(cartStub{}, nil)
	for _, tc := range []struct {
		qty  int32
		add  bool
		want error
	}{
		{3, false, stockError}, {1, true, stockError}, {1, false, ErrMissing},
	} {
		_, err := service.Change(t.Context(), mutation{1, 2, tc.qty, tc.add})
		if err != tc.want {
			t.Errorf("qty %d add %v got %v", tc.qty, tc.add, err)
		}
	}
}
