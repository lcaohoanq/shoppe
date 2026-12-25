package category

import (
	"net/http"

	"github.com/lcaohoanq/shoppe/backend/internal/platform/httpx"
)

func New(service *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := service.List(r.Context())
		if err != nil {
			httpx.Internal(w, err)
			return
		}
		httpx.OK(w, data)
	}
}
