package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

func TestRejectInvalidAccess(t *testing.T) {
	key := []byte("test-only")
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{1, 1, jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))}}).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	protected := middleware.Require(NewService(nil, nil, key))(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("access granted") }))
	for _, token := range []string{"", "invalid", expired} {
		r := httptest.NewRequest("GET", "/me", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		protected.ServeHTTP(w, r)
		if w.Code != 401 || strings.Contains(w.Body.String(), "EXPIRED_TOKEN") != (token == expired) {
			t.Errorf("unexpected response %d %s", w.Code, w.Body)
		}
	}
}
