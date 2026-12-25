package product

import (
	"net/http/httptest"
	"testing"
)

func TestInvalidFilters(t *testing.T) {
	for _, query := range []string{"sort_by=price%20DESC", "order=other", "price_min=10&price_max=9", "limit=101", "page=0", "rating_filter=NaN", "category=-1"} {
		w := httptest.NewRecorder()
		New(nil).List(w, httptest.NewRequest("GET", "/products?"+query, nil))
		if w.Code != 400 {
			t.Errorf("accepted %q", query)
		}
	}
}
