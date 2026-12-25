package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"testing"

	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

type sessionsStub struct {
	Repository
	session middleware.Session
	digest  []byte
}

func (s *sessionsStub) Lookup(_ context.Context, digest []byte) (middleware.Session, error) {
	s.digest = digest
	return s.session, nil
}

func (s *sessionsStub) Active(_ context.Context, session middleware.Session) (bool, error) {
	return session == s.session, nil
}

func TestRefreshAndRevocation(t *testing.T) {
	repo := &sessionsStub{session: middleware.Session{UserID: 1, ID: 2}}
	service := NewService(repo, nil, []byte("test-only"))
	out, err := service.Refresh(t.Context(), "token")
	digest := sha256.Sum256([]byte("token"))
	if err != nil || !bytes.Equal(repo.digest, digest[:]) {
		t.Fatalf("refresh failed: %v", err)
	}
	if session, err := service.Authenticate(t.Context(), out.Access); err != nil || session != repo.session {
		t.Fatalf("wrong session %v %v", session, err)
	}
	repo.session = middleware.Session{}
	if _, err := service.Authenticate(t.Context(), out.Access); err != middleware.ErrEnded {
		t.Fatalf("revoked session returned %v", err)
	}
}
