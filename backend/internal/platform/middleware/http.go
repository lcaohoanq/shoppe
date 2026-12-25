package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/httpx"
)

type Session struct{ UserID, ID int64 }

type sessionKey struct{}

func WithSession(r *http.Request, s Session) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), sessionKey{}, s))
}

func Current(r *http.Request) Session { return r.Context().Value(sessionKey{}).(Session) }

func CORS(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, expire-access-token, expire-refresh-token")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

var (
	ErrExpired = errors.New("expired token")
	ErrInvalid = errors.New("invalid token")
	ErrEnded   = errors.New("session ended")
)

type Authenticator interface {
	Authenticate(context.Context, string) (Session, error)
}

func Require(a Authenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s, err := a.Authenticate(r.Context(), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			switch err {
			case ErrExpired:
				httpx.Reply(w, 401, "Expired token", map[string]string{"name": "EXPIRED_TOKEN"})
			case ErrInvalid:
				httpx.Fail(w, 401, "Unauthorized")
			case ErrEnded:
				httpx.Fail(w, 401, "Session ended")
			case nil:
				next.ServeHTTP(w, WithSession(r, s))
			default:
				httpx.Internal(w, err)
			}
		})
	}
}

func Recover(next http.Handler) http.Handler { return chimw.Recoverer(next) }
