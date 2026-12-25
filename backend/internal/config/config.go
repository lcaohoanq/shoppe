package config

import (
	"crypto/rand"
	"errors"
	"log/slog"
	"os"
)

type Config struct {
	DatabaseURL, Addr, Uploads, Origin string
	Secret                             []byte
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Load() (Config, error) {
	c := Config{
		DatabaseURL: env("DATABASE_URL", "postgres://shoppe:shoppe@localhost:5432/shoppe?sslmode=disable"),
		Addr:        env("ADDR", ":8080"),
		Uploads:     env("UPLOAD_DIR", "uploads"),
		Origin:      env("CLIENT_ORIGIN", "http://localhost:4000"),
		Secret:      []byte(os.Getenv("JWT_SECRET")),
	}
	if len(c.Secret) == 0 {
		c.Secret = make([]byte, 32)
		rand.Read(c.Secret)
		slog.Warn("Using a temporary JWT key. Access tokens expire on restart.")
	} else if len(c.Secret) < 32 {
		return c, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	return c, nil
}
