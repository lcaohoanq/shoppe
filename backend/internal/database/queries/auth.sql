-- name: CreateSession :one
INSERT INTO refresh_tokens(user_id,digest,expires_at)
 SELECT users.id,@digest::bytea,@expires_at::timestamptz FROM users WHERE users.id = @user_id AND password_hash = @password_hash FOR UPDATE RETURNING refresh_tokens.id;

-- name: SessionByDigest :one
SELECT user_id,id FROM refresh_tokens WHERE digest=$1 AND expires_at>now();

-- name: ActiveSession :one
SELECT EXISTS(SELECT FROM refresh_tokens WHERE id=$1 AND user_id=$2 AND expires_at>now());

-- name: EndSession :exec
DELETE FROM refresh_tokens WHERE id=$1;
