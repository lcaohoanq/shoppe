package user

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/httpx"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

type Handler struct{ service *Service }

func New(service *Service) *Handler { return &Handler{service} }

func (h *Handler) Routes(r chi.Router) {
	r.Get("/me", h.me)
	r.Patch("/user", h.update)
	r.Patch("/auth/change-password", h.password)
	r.Post("/user/upload-avatar", h.avatar)
}

func (h *Handler) ServeAvatar(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "file")
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name[0] == '.' {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, filepath.Join(h.service.dir, name))
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.Profile(r.Context(), middleware.Current(r).UserID)
	if err != nil {
		httpx.Internal(w, err)
		return
	}
	httpx.OK(w, data)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var in *patch
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in == nil || in.Gender != nil && *in.Gender != "MALE" && *in.Gender != "FEMALE" && *in.Gender != "OTHERS" {
		httpx.Fail(w, 422, "Invalid profile")
		return
	}
	var birth *time.Time
	if in.Birth != nil {
		t, err := time.Parse(time.DateOnly, *in.Birth)
		if err != nil {
			t, err = time.Parse(time.RFC3339, *in.Birth)
		}
		if err != nil || t.After(time.Now()) || t.Year() < 1 {
			httpx.Fail(w, 422, "Invalid birth date")
			return
		}
		birth = &t
	}
	if in.Phone == nil {
		in.Phone = in.PhoneNumber
	}
	err := h.service.Update(r.Context(), middleware.Current(r).UserID, profileUpdate{in.Name, in.Address, in.Phone, in.Gender, birth})
	if err != nil {
		httpx.Internal(w, err)
		return
	}
	h.me(w, r)
}

func (h *Handler) password(w http.ResponseWriter, r *http.Request) {
	var in passwordChange
	if !httpx.Decode(w, r, &in) {
		return
	}
	if len(in.New) < 6 || len(in.New) > 72 || len(in.Password) > 72 {
		httpx.Fail(w, 422, "Invalid password length")
		return
	}
	err := h.service.Password(r.Context(), middleware.Current(r).UserID, in)
	switch err {
	case ErrIncorrect:
		httpx.Fail(w, 422, err.Error())
	case ErrChanged:
		httpx.Fail(w, 409, err.Error())
	case nil:
		httpx.OK(w, nil)
	default:
		httpx.Internal(w, err)
	}
}

const maxAvatar = 1 << 20

func (h *Handler) avatar(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAvatar+65536)
	f, _, err := r.FormFile("image")
	if err != nil {
		httpx.Fail(w, 400, "Expected image up to 1 MB")
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxAvatar+1))
	if err != nil || len(b) > maxAvatar {
		httpx.Fail(w, 413, "Image exceeds 1 MB")
		return
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || (format != "jpeg" && format != "png") || cfg.Width > 4096 || cfg.Height > 4096 {
		httpx.Fail(w, 422, "Expected JPEG or PNG up to 4096 pixels per side")
		return
	}
	if _, _, err = image.Decode(bytes.NewReader(b)); err != nil {
		httpx.Fail(w, 422, "Invalid image")
		return
	}
	name, err := h.service.Avatar(r.Context(), middleware.Current(r).UserID, b, format)
	if err != nil {
		httpx.Internal(w, err)
		return
	}
	httpx.OK(w, name)
}
