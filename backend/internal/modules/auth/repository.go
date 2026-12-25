package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lcaohoanq/shoppe/backend/internal/database/db"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

type repository struct{ q *db.Queries }

func NewRepository(q *db.Queries) Repository { return &repository{q} }

func (r *repository) Start(ctx context.Context, id int64, digest []byte, expires time.Time, hash string) (int64, error) {
	return r.q.CreateSession(ctx, db.CreateSessionParams{UserID: id, Digest: digest, ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true}, PasswordHash: hash})
}

func (r *repository) Lookup(ctx context.Context, digest []byte) (middleware.Session, error) {
	row, err := r.q.SessionByDigest(ctx, digest)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Session{}, ErrRefresh
	}
	return middleware.Session{ID: row.ID, UserID: row.UserID}, err
}

func (r *repository) Active(ctx context.Context, s middleware.Session) (bool, error) {
	return r.q.ActiveSession(ctx, db.ActiveSessionParams{ID: s.ID, UserID: s.UserID})
}

func (r *repository) End(ctx context.Context, id int64) error { return r.q.EndSession(ctx, id) }
