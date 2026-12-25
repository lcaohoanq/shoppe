package user

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"testing"
)

func TestRejectInvalidAvatar(t *testing.T) {
	for size, status := range map[int]int{16: 422, maxAvatar + 1: 413} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		file, err := writer.CreateFormFile("image", "photo.jpg")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = file.Write(make([]byte, size)); err != nil {
			t.Fatal(err)
		}
		if err = writer.Close(); err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("POST", "/user/upload-avatar", &body)
		r.Header.Set("Content-Type", writer.FormDataContentType())
		w := httptest.NewRecorder()
		New(NewService(nil, t.TempDir())).avatar(w, r)
		if w.Code != status {
			t.Errorf("size %d returned %d", size, w.Code)
		}
	}
}
