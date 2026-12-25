package httpx

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
)

func Reply(w http.ResponseWriter, status int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"status_code": status, "is_success": status < 400, "message": message, "data": data})
}

func OK(w http.ResponseWriter, data any) { Reply(w, 200, "OK", data) }

func Fail(w http.ResponseWriter, status int, msg string) { Reply(w, status, msg, nil) }

func Internal(w http.ResponseWriter, err error) {
	slog.Error("request failed", "error", err)
	Fail(w, 500, "Internal error")
}

func Decode(w http.ResponseWriter, r *http.Request, dest any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if d.Decode(dest) != nil || d.Decode(new(any)) != io.EOF {
		Fail(w, 400, "Invalid JSON")
		return false
	}
	return true
}
