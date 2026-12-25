package cart

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectInvalidQuantity(t *testing.T) {
	for _, add := range []bool{false, true} {
		for _, qty := range []string{"0", "-1", "2147483648"} {
			body := `{"product_id":"1","quantity":` + qty + `,"buy_count":` + qty + `}`
			w := httptest.NewRecorder()
			New(nil).Change(add)(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
			if w.Code != 422 {
				t.Errorf("add=%t quantity=%s returned %d", add, qty, w.Code)
			}
		}
	}
}
