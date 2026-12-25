package app

import (
	"testing"

	"github.com/lcaohoanq/shoppe/backend/internal/config"
	"github.com/lcaohoanq/shoppe/backend/internal/testdb"
)

func TestRouting(t *testing.T) {
	c := client{h: Router(NewServices(nil, config.Config{}), nil, "http://localhost:4000", testdb.Path(t, "seeds/images"))}
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/me", 401},
		{"PATCH", "/user", 401},
		{"PATCH", "/auth/change-password", 401},
		{"POST", "/user/upload-avatar", 401},
		{"POST", "/auth/logout", 401},
		{"GET", "/carts", 401},
		{"DELETE", "/carts", 401},
		{"PUT", "/carts/update-purchase", 401},
		{"POST", "/carts/add-to-cart", 401},
		{"POST", "/carts/buy-products", 401},
		{"OPTIONS", "/carts", 204},
		{"GET", "/products/invalid", 400},
		{"POST", "/products/1", 405},
		{"GET", "/products/1/extra", 404},
		{"HEAD", "/assets/images/ee7dc957-1e38-4dd4-9cb9-6b56e5fe363f_DSCF1023.JPG", 200},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := c.send(tc.method, tc.path, "")
			if w.Code != tc.status {
				t.Errorf("got %d, want %d", w.Code, tc.status)
			}
			if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:4000" {
				t.Error("missing CORS origin")
			}
		})
	}
}
