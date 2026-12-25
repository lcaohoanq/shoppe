package product

import (
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
)

type List struct {
	Products   json.RawMessage  `json:"products"`
	Pagination map[string]int64 `json:"pagination"`
}

func parse(q url.Values) (filters, error) {
	var f filters
	bad := errors.New("Invalid product filters")
	number := func(key string, def int64) int64 {
		if q.Get(key) == "" {
			return def
		}
		v, e := strconv.ParseInt(q.Get(key), 10, 64)
		if e != nil {
			return -1
		}
		return v
	}
	f.page = number("page", 1)
	f.limit = number("limit", 20)
	f.category = number("category", 0)
	f.exclude = number("exclude", 0)
	f.min = number("price_min", 0)
	f.max = number("price_max", 1<<63-1)
	f.name = q.Get("name")
	if f.page < 1 || f.page > 1<<31 || f.limit < 1 || f.limit > 100 || f.category < 0 || f.exclude < 0 || f.min < 0 || f.max < f.min {
		return f, bad
	}
	if v := q.Get("rating_filter"); v != "" {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil || !(n >= 0 && n <= 5) {
			return f, bad
		}
		f.rating = n
	}
	f.sort = map[string]string{"": "created_at", "createdAt": "created_at", "sold": "sold", "view": "view", "price": "price"}[q.Get("sort_by")]
	if f.sort == "" {
		return f, bad
	}
	switch q.Get("order") {
	case "asc":
		f.sort += " ASC"
	case "", "desc":
		f.sort += " DESC"
	default:
		return f, bad
	}
	return f, nil
}
