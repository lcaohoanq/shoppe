package auth

import (
	"net/http"
	"net/mail"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/lcaohoanq/shoppe/backend/internal/modules/user"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/httpx"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

type Handler struct{ service *Service }

func New(service *Service) *Handler { return &Handler{service} }

func (h *Handler) Routes(r chi.Router) {
	r.Post("/auth/register", h.authenticate(true))
	r.Post("/auth/login", h.authenticate(false))
	r.With(middleware.Require(h.service)).Post("/auth/logout", h.logout)
	r.Post("/refresh-access-token", h.refresh)
}

func (h *Handler) authenticate(create bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in credentials
		if !httpx.Decode(w, r, &in) {
			return
		}
		email := strings.ToLower(strings.TrimSpace(in.Email))
		addr, err := mail.ParseAddress(email)
		if err != nil || addr.Address != email || len(email) > 254 || len(in.Password) < 6 || len(in.Password) > 72 {
			httpx.Fail(w, 422, "Use a valid email and a password of 6–72 bytes")
			return
		}
		out, err := h.service.Login(r.Context(), email, in.Password, create)
		switch err {
		case user.ErrDuplicate:
			httpx.Fail(w, 409, err.Error())
		case ErrCredentials:
			httpx.Fail(w, 401, err.Error())
		case nil:
			httpx.OK(w, out)
		default:
			httpx.Internal(w, err)
		}
	}
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var in refreshRequest
	if !httpx.Decode(w, r, &in) {
		return
	}
	out, err := h.service.Refresh(r.Context(), in.Token)
	switch err {
	case ErrRefresh:
		httpx.Fail(w, 401, err.Error())
	case nil:
		httpx.OK(w, out)
	default:
		httpx.Internal(w, err)
	}
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Logout(r.Context(), middleware.Current(r).ID); err != nil {
		httpx.Internal(w, err)
		return
	}
	httpx.OK(w, nil)
}
