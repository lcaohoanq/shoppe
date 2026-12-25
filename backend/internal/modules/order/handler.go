package order

import (
	"net/http"

	"github.com/lcaohoanq/shoppe/backend/internal/platform/httpx"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

type Handler struct{ service *Service }

func New(service *Service) *Handler { return &Handler{service} }

func (h *Handler) Buy(w http.ResponseWriter, r *http.Request) {
	var input []requestItem
	if !httpx.Decode(w, r, &input) {
		return
	}
	items, ok := validate(input)
	if !ok {
		httpx.Fail(w, 422, "Expected unique product IDs and positive quantities")
		return
	}
	data, err := h.service.Buy(r.Context(), middleware.Current(r).UserID, items)
	switch err {
	case missing, changed, insufficient:
		httpx.Fail(w, 409, err.Error())
	case nil:
		httpx.OK(w, data)
	default:
		httpx.Internal(w, err)
	}
}
