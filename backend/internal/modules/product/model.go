package product

type filters struct {
	page, limit, min, max, category, exclude int64
	rating                                   float64
	sort, name                               string
}
