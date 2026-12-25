package category

import (
	"context"
	"errors"
	"testing"
)

type categoryStub struct{ err error }

func (c categoryStub) Categories(context.Context) (List, error) { return nil, c.err }

func TestListFailure(t *testing.T) {
	failure := errors.New("catalog unavailable")
	if _, err := NewService(categoryStub{failure}).List(t.Context()); err != failure {
		t.Fatalf("got %v", err)
	}
}
