package model

import (
	"context"
	"strings"
	"testing"
)

func TestSHA256FileContent(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"abc", "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
	} {
		got, err := SHA256FileContent(context.Background(), strings.NewReader(c.in), int64(len(c.in)))
		if err != nil || got != c.want {
			t.Fatal(got, err)
		}
	}
	for _, size := range []int64{-1, 2, 4} {
		if _, err := SHA256FileContent(context.Background(), strings.NewReader("abc"), size); err == nil {
			t.Fatal("size mismatch accepted", size)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := SHA256FileContent(ctx, strings.NewReader("abc"), 3); err == nil {
		t.Fatal("cancelled hash accepted")
	}
}
