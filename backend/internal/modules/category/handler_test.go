package category

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	queries "github.com/lcaohoanq/shoppe/backend/internal/database/db"
	"github.com/lcaohoanq/shoppe/backend/internal/testdb"
)

func TestNestedCategories(t *testing.T) {
	db := testdb.New(t)
	w := httptest.NewRecorder()
	New(NewService(NewRepository(queries.New(db))))(w, httptest.NewRequest("GET", "/categories", nil))
	var response struct {
		Data []struct {
			ID            int
			Subcategories []struct {
				Parent int `json:"category_id"`
			}
		}
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || len(response.Data) != 27 {
		t.Fatalf("unexpected categories: %.200s", w.Body.String())
	}
	count := 0
	for _, category := range response.Data {
		for _, sub := range category.Subcategories {
			count++
			if sub.Parent != category.ID {
				t.Fatal("subcategory under wrong parent")
			}
		}
	}
	if count != 286 {
		t.Fatalf("got %d subcategories", count)
	}
}
