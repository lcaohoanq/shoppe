package user

import (
	"context"
	"errors"
	"os"
	"testing"
)

type failedAvatar struct {
	Repository
	failure error
}

func (f failedAvatar) SetAvatar(context.Context, int64, string) error { return f.failure }

func TestAvatarCleanup(t *testing.T) {
	dir := t.TempDir()
	failure := errors.New("write failed")
	_, err := NewService(failedAvatar{failure: failure}, dir).Avatar(t.Context(), 1, []byte("data"), "png")
	if err != failure {
		t.Fatalf("got %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("avatar left behind: %v %v", entries, err)
	}
}
