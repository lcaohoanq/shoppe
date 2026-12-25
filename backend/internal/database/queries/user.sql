-- name: CreateUser :one
INSERT INTO users(email,password_hash) VALUES($1,$2) RETURNING id;

-- name: FindAccount :one
SELECT id,password_hash FROM users WHERE email=$1;

-- name: Profile :one
SELECT jsonb_build_object(
 'id',id,'_id',id::text,'username',email,'email',email,'name',name,'phone',phone,'phone_number',phone,
 'avatar',avatar,'date_of_birth',date_of_birth,'gender',gender,'address',address,'roles',ARRAY['User'],
 'role_name','User','is_active',true,'status','ACTIVE','preferred_currency','VND','preferred_language','vi',
 'created_at',created_at,'updated_at',updated_at,'createdAt',created_at,'updatedAt',updated_at)::jsonb AS profile
 FROM users WHERE id=$1;

-- name: UpdateProfile :exec
UPDATE users SET name=coalesce(sqlc.narg(name)::text,name),
 address=coalesce(sqlc.narg(address)::text,address),
 phone=coalesce(sqlc.narg(phone)::text,phone),
 gender=coalesce(sqlc.narg(gender)::text,gender),
 date_of_birth=coalesce(sqlc.narg(birth)::date,date_of_birth),
 updated_at=now() WHERE id = @id;

-- name: PasswordHash :one
SELECT password_hash FROM users WHERE id=$1;

-- name: ChangePassword :execrows
UPDATE users SET password_hash = @new_hash,updated_at=now() WHERE id = @id AND password_hash = @old_hash;

-- name: RevokeSessions :exec
DELETE FROM refresh_tokens WHERE user_id=$1;

-- name: SetAvatar :exec
UPDATE users SET avatar=$2,updated_at=now() WHERE id=$1;
