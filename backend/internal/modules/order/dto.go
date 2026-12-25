package order

import (
	"encoding/json"
	"sort"
)

type requestItem struct {
	Product json.Number `json:"product_id"`
	Count   int64       `json:"buy_count"`
}

func validate(input []requestItem) ([]line, bool) {
	if len(input) == 0 {
		return nil, false
	}
	items := make([]line, len(input))
	seen := map[int64]bool{}
	for i, v := range input {
		id, err := v.Product.Int64()
		if err != nil || id < 1 || seen[id] || v.Count < 1 || v.Count > 1<<31-1 {
			return nil, false
		}
		seen[id] = true
		items[i] = line{id, v.Count}
	}
	// All checkouts acquire product locks in the same order.
	sort.Slice(items, func(i, j int) bool { return items[i].id < items[j].id })
	return items, true
}
