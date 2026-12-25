package app

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lcaohoanq/shoppe/backend/internal/config"
	"github.com/lcaohoanq/shoppe/backend/internal/testdb"
)

type client struct {
	h     http.Handler
	token string
}

func (c client) send(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Authorization", c.token)
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	return w
}

func (c client) check(t *testing.T, method, path, body string, status int) json.RawMessage {
	t.Helper()
	w := c.send(method, path, body)
	if w.Code != status {
		t.Fatalf("%s %s: got %d, want %d: %.400s", method, path, w.Code, status, w.Body.String())
	}
	var response struct{ Data json.RawMessage }
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Data
}

func decode[T any](t *testing.T, data json.RawMessage) T {
	t.Helper()
	var dst T
	if err := json.Unmarshal(data, &dst); err != nil {
		t.Fatal(err)
	}
	return dst
}

type tokens struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
}

const credentials = `{"email":"shopper@example.com","password":"secret123"}`
const add = "/carts/add-to-cart"
const buy = "/carts/buy-products"
const one = `[{"product_id":"1","buy_count":1}]`

func TestAPI(t *testing.T) {
	db := testdb.New(t)
	c := client{h: Router(NewServices(db, config.Config{Secret: []byte(rand.Text()), Uploads: t.TempDir()}), db.Ping, "", testdb.Path(t, "seeds/images"))}
	c.check(t, "GET", "/health", "", 200)
	c.check(t, "GET", "/me", "", 401)
	c.check(t, "POST", "/auth/register", credentials, 200)
	c.check(t, "POST", "/auth/register", credentials, 409)
	login := decode[tokens](t, c.check(t, "POST", "/auth/login", credentials, 200))
	c.token = "Bearer " + login.Access
	payload := fmt.Sprintf(`{"refresh_token":%q}`, login.Refresh)
	access := decode[tokens](t, c.check(t, "POST", "/refresh-access-token", payload, 200))
	c.token = access.Access
	c.check(t, "PATCH", "/user", `{"name":"Shopper","date_of_birth":"2000-12-31"}`, 200)
	if decode[struct{ Name string }](t, c.check(t, "GET", "/me", "", 200)).Name != "Shopper" {
		t.Fatal("profile not saved")
	}
	testAvatar(t, c)
	list := decode[struct{ Products []struct{ ID string } }](t, c.check(t, "GET", "/products?name=wallet&category=50&price_min=6671875&price_max=6671875&rating_filter=2&sort_by=price&order=asc&limit=1", "", 200))
	if len(list.Products) != 1 || list.Products[0].ID != "2" {
		t.Fatal("unexpected filtered products")
	}
	c.check(t, "GET", "/products/1", "", 200)
	c.check(t, "GET", "/products/99999", "", 404)
	c.check(t, "POST", add, `{"product_id":"1","quantity":2}`, 200)
	c.check(t, "PUT", "/carts/update-purchase", `{"product_id":1,"buy_count":1}`, 200)
	c.check(t, "POST", buy, one, 200)
	if string(c.check(t, "GET", "/carts?status=-1", "", 200)) != "[]" {
		t.Fatal("cart not empty")
	}
	if _, err := db.Exec(t.Context(), "UPDATE products SET price=0 WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"0", "1", "2"} {
		items := decode[[]struct {
			Price   int
			Product struct{ Price int }
		}](t, c.check(t, "GET", "/carts?status="+status, "", 200))
		if status == "2" {
			if len(items) != 0 {
				t.Fatal("wrong status")
			}
			continue
		}
		if len(items) != 1 || items[0].Price != 1805971 || items[0].Product.Price != 1805971 {
			t.Fatal("wrong price snapshot")
		}
	}
	c.check(t, "POST", "/auth/logout", "", 200)
	c.check(t, "GET", "/me", "", 401)
	c.check(t, "POST", "/refresh-access-token", payload, 401)
	c.token = decode[tokens](t, c.check(t, "POST", "/auth/login", credentials, 200)).Access
	c.check(t, "PATCH", "/auth/change-password", `{"password":"secret123","new_password":"changed123"}`, 200)
	c.check(t, "GET", "/me", "", 401)
	c.check(t, "POST", "/auth/login", credentials, 401)
}

func testAvatar(t *testing.T, c client) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("image", "avatar.png")
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(file, image.NewGray(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/v1/user/upload-avatar", &body)
	req.Header.Set("Authorization", c.token)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	var result struct{ Data string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil {
		t.Fatal(w.Body.String())
	}
	img := c.send("GET", "/images/"+result.Data, "")
	if img.Code != 200 || img.Header().Get("Content-Type") != "image/png" {
		t.Fatal("avatar unavailable")
	}
}

func TestCheckoutAtomicity(t *testing.T) {
	db := testdb.New(t)
	c := client{h: Router(NewServices(db, config.Config{Secret: []byte(rand.Text())}), db.Ping, "", testdb.Path(t, "seeds/images"))}
	c.token = decode[tokens](t, c.check(t, "POST", "/auth/register", credentials, 200)).Access
	other := client{h: c.h}
	other.token = decode[tokens](t, other.check(t, "POST", "/auth/register", strings.Replace(credentials, "shopper", "other", 1), 200)).Access
	c.check(t, "POST", add, `{"product_id":1,"quantity":1}`, 200)
	c.check(t, "POST", add, `{"product_id":2,"quantity":1}`, 200)
	other.check(t, "POST", add, `{"product_id":1,"quantity":1}`, 200)
	if _, err := db.Exec(t.Context(), "UPDATE products SET quantity=2-id WHERE id IN (1,2)"); err != nil {
		t.Fatal(err)
	}
	c.check(t, "POST", buy, `[{"product_id":1,"buy_count":1},{"product_id":2,"buy_count":1}]`, 409)
	assertState := func(stock, orders, items, cart int) {
		t.Helper()
		var s, o, i, a int
		if err := db.QueryRow(t.Context(), `SELECT quantity,(SELECT count(*) FROM orders),(SELECT count(*) FROM order_items),(SELECT count(*) FROM cart_items) FROM products WHERE id=1`).Scan(&s, &o, &i, &a); err != nil {
			t.Fatal(err)
		}
		if s != stock || o != orders || i != items || a != cart {
			t.Fatalf("stock=%d orders=%d items=%d cart=%d", s, o, i, a)
		}
	}
	assertState(1, 0, 0, 3)
	start := make(chan struct{})
	results := make(chan int, 2)
	for _, buyer := range []client{c, other} {
		go func() { <-start; results <- buyer.send("POST", buy, one).Code }()
	}
	close(start)
	a, b := <-results, <-results
	if !(a == 200 && b == 409 || a == 409 && b == 200) {
		t.Fatalf("concurrent checkout returned %d and %d", a, b)
	}
	assertState(0, 1, 1, 2)
	cart := decode[[]struct {
		ID string `json:"_id"`
	}](t, c.check(t, "GET", "/carts", "", 200))
	ids := fmt.Sprintf("[%q]", cart[0].ID)
	for _, buyer := range []client{other, c} {
		result := decode[struct {
			Deleted int `json:"deleted_count"`
		}](t, buyer.check(t, "DELETE", "/carts", ids, 200))
		if (buyer.token == c.token) != (result.Deleted == 1) {
			t.Fatal("cart ownership check failed")
		}
	}
	assertState(0, 1, 1, 1)
}

func TestProductPages(t *testing.T) {
	pool := testdb.New(t)
	c := client{h: Router(NewServices(pool, config.Config{}), pool.Ping, "", testdb.Path(t, "seeds/images"))}
	type result struct {
		Products []struct {
			ID    string
			Price int64
		}
		Pagination map[string]int
	}
	var lastPrice int64
	seen := map[string]bool{}
	for page := 1; page <= 6; page++ {
		path := fmt.Sprintf("/products?sort_by=price&order=asc&limit=100&page=%d&exclude=1", page)
		data := decode[result](t, c.check(t, "GET", path, "", 200))
		want := min(100, max(0, 499-(page-1)*100))
		if len(data.Products) != want {
			t.Fatalf("page %d got %d products, want %d", page, len(data.Products), want)
		}
		if data.Pagination["page_size"] != 5 || data.Pagination["page"] != page || data.Products == nil {
			t.Fatalf("page %d: %v", page, data.Pagination)
		}
		for _, p := range data.Products {
			if p.ID == "1" || seen[p.ID] || p.Price < lastPrice {
				t.Fatalf("unexpected product on page %d: %v", page, p)
			}
			seen[p.ID] = true
			lastPrice = p.Price
		}
	}
	if len(seen) != 499 {
		t.Fatalf("got %d products", len(seen))
	}
}
