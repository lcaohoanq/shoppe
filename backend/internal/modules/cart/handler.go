package cart

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/lcaohoanq/shoppe/backend/internal/platform/httpx"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

type Handler struct{ service *Service }

func New(service *Service) *Handler { return &Handler{service} }

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	status := -1
	if v := r.URL.Query().Get("status"); v != "" && v != "-1" {
		var err error
		status, err = strconv.Atoi(v)
		if err != nil || status < 0 || status > 5 {
			httpx.Fail(w, 400, "Invalid status")
			return
		}
	}
	items, err := h.service.List(r.Context(), middleware.Current(r).UserID, status)
	if err != nil {
		httpx.Internal(w, err)
		return
	}
	httpx.OK(w, items)
}

func (h *Handler) Change(add bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in change
		if !httpx.Decode(w, r, &in) {
			return
		}
		id, err := in.Product.Int64()
		qty := in.Count
		if add {
			qty = in.Quantity
		}
		if err != nil || id < 1 || qty < 1 || qty > 1<<31-1 {
			httpx.Fail(w, 422, "Invalid product or quantity")
			return
		}
		item, err := h.service.Change(r.Context(), mutation{middleware.Current(r).UserID, id, int32(qty), add})
		switch err {
		case ErrMissing:
			httpx.Fail(w, 404, "Product or cart item not found")
		case stockError:
			httpx.Fail(w, 409, err.Error())
		case nil:
			httpx.OK(w, item)
		default:
			httpx.Internal(w, err)
		}
	}
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	var input []json.Number
	if !httpx.Decode(w, r, &input) {
		return
	}
	if len(input) == 0 {
		httpx.Fail(w, 422, "Missing purchase IDs")
		return
	}
	ids := make([]int64, len(input))
	for i, v := range input {
		id, err := v.Int64()
		if err != nil || id < 1 {
			httpx.Fail(w, 422, "Invalid purchase ID")
			return
		}
		ids[i] = id
	}
	count, err := h.service.Remove(r.Context(), middleware.Current(r).UserID, ids)
	if err != nil {
		httpx.Internal(w, err)
		return
	}
	httpx.OK(w, map[string]int64{"deleted_count": count})
}
