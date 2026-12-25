package cart

import "encoding/json"

type change struct {
	Product  json.Number `json:"product_id"`
	Quantity int64       `json:"quantity"`
	Count    int64       `json:"buy_count"`
}
