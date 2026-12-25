package user

import "time"

type Account struct {
	ID           int64
	PasswordHash string
}

type profileUpdate struct {
	name, address, phone, gender *string
	birth                        *time.Time
}
