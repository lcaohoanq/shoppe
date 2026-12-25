package cart

type mutation struct {
	userID, productID int64
	quantity          int32
	add               bool
}
