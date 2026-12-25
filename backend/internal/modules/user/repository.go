package user

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lcaohoanq/shoppe/backend/internal/database/db"
)

type repository struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func NewRepository(pool *pgxpool.Pool) Repository { return &repository{pool, db.New(pool)} }

func (r *repository) Create(ctx context.Context, email, hash string) (int64, error) {
	id, err := r.q.CreateUser(ctx, db.CreateUserParams{Email: email, PasswordHash: hash})
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return 0, ErrDuplicate
	}
	return id, err
}

func (r *repository) Account(ctx context.Context, email string) (Account, error) {
	row, err := r.q.FindAccount(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrUnknown
	}
	return Account{row.ID, row.PasswordHash}, err
}

func (r *repository) Profile(ctx context.Context, id int64) (json.RawMessage, error) {
	return r.q.Profile(ctx, id)
}

func (r *repository) Update(ctx context.Context, id int64, u profileUpdate) error {
	var birth pgtype.Date
	if u.birth != nil {
		birth = pgtype.Date{Time: *u.birth, Valid: true}
	}
	return r.q.UpdateProfile(ctx, db.UpdateProfileParams{ID: id, Name: u.name, Phone: u.phone, Gender: u.gender, Address: u.address, Birth: birth})
}

func (r *repository) PasswordHash(ctx context.Context, id int64) (string, error) {
	return r.q.PasswordHash(ctx, id)
}

func (r *repository) ReplacePassword(ctx context.Context, id int64, old, hash string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, err := q.ChangePassword(ctx, db.ChangePasswordParams{ID: id, NewHash: hash, OldHash: old})
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrChanged
		}
		return q.RevokeSessions(ctx, id)
	})
}

func (r *repository) SetAvatar(ctx context.Context, id int64, name string) error {
	return r.q.SetAvatar(ctx, db.SetAvatarParams{ID: id, Avatar: name})
}
