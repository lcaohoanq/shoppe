package product

import (
	"context"
	"encoding/json"
	"testing"
)

type catalogStub struct {
	Repository
	total int64
}

func (c catalogStub) Search(context.Context, filters) (json.RawMessage, int64, error) {
	return json.RawMessage("[]"), c.total, nil
}

func TestPagination(t *testing.T) {
	for total, pages := range map[int64]int64{0: 0, 1: 1, 20: 1, 21: 2} {
		out, err := NewService(catalogStub{total: total}).List(t.Context(), filters{page: 3, limit: 20})
		if err != nil || out.Pagination["page_size"] != pages || out.Pagination["page"] != 3 || out.Pagination["limit"] != 20 {
			t.Errorf("total %d returned %v, %v", total, out.Pagination, err)
		}
	}
}
