package auth

import (
	"encoding/json"
	"time"
)

type credentials struct{ Email, Password string }

type refreshRequest struct {
	Token string `json:"refresh_token"`
}

type response struct {
	Access         string          `json:"access_token"`
	Expires        time.Time       `json:"expires"`
	User           json.RawMessage `json:"user,omitempty"`
	Refresh        string          `json:"refresh_token,omitempty"`
	RefreshExpires *time.Time      `json:"expires_refresh_token,omitempty"`
}
