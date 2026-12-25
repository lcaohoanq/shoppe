package order

import (
	"context"
	"encoding/json"
	"testing"
)

type checkoutStub struct {
	Repository
	Transaction
	stock, cart, remaining int64
	recorded               productStock
}

func (c *checkoutStub) Checkout(_ context.Context, fn func(Transaction) error) error { return fn(c) }

func (c *checkoutStub) Create(context.Context, int64) (int64, error) { return 3, nil }

func (c *checkoutStub) Product(context.Context, int64) (productStock, error) {
	return productStock{c.stock, 50, 60}, nil
}

func (c *checkoutStub) CartQuantity(context.Context, int64, int64) (int64, error) { return c.cart, nil }

func (c *checkoutStub) Record(_ context.Context, _ int64, _ line, p productStock) error {
	c.recorded = p
	return nil
}

func (c *checkoutStub) ReduceCart(_ context.Context, _, _, remaining int64) error {
	c.remaining = remaining
	return nil
}

func (c *checkoutStub) Purchases(context.Context, int64, int64) ([]json.RawMessage, error) {
	return nil, nil
}

func TestPartialCheckout(t *testing.T) {
	for _, tc := range []struct {
		stock, cart int64
		want        error
	}{{1, 3, insufficient}, {3, 1, changed}, {3, 3, nil}} {
		repo := &checkoutStub{stock: tc.stock, cart: tc.cart}
		_, err := NewService(repo).Buy(t.Context(), 1, []line{{2, 2}})
		if err != tc.want {
			t.Fatalf("got %v, want %v", err, tc.want)
		}
		if err != nil && repo.recorded.price != 0 {
			t.Fatal("recorded rejected purchase")
		}
		if err == nil && (repo.remaining != 1 || repo.recorded != (productStock{3, 50, 60})) {
			t.Fatal("incorrect price snapshot or remainder")
		}
	}
}
