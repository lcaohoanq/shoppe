package product

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/httpx"
)

type Handler struct{ service *Service }

func New(service *Service) *Handler { return &Handler{service} }

func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		httpx.Fail(w, 400, "Invalid product ID")
		return
	}
	data, err := h.service.Detail(r.Context(), id)
	if err == ErrNotFound {
		httpx.Fail(w, 404, err.Error())
		return
	}
	if err != nil {
		httpx.Internal(w, err)
		return
	}
	httpx.OK(w, data)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	f, err := parse(r.URL.Query())
	if err != nil {
		httpx.Fail(w, 400, err.Error())
		return
	}
	data, err := h.service.List(r.Context(), f)
	if err != nil {
		httpx.Internal(w, err)
		return
	}
	httpx.OK(w, data)
}
