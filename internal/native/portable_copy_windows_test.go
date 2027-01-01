//go:build windows && amd64

package native

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

type portableReaderFunc func([]byte) (int, error)

func (f portableReaderFunc) Read(p []byte) (int, error) { return f(p) }

func TestPortableCopyNativeNoOverwriteAndPartialCleanup(t *testing.T) {
	folder := t.TempDir()
	name := "device.txt"
	target := filepath.Join(folder, name)
	run := func(r io.Reader, n uint64, job *liveFileProgress) error {
		return publishPortableCopy(folder, name, n, r, job, time.Now().Add(10*time.Second))
	}
	assert := func(expected string, exists bool) {
		t.Helper()
		b, e := os.ReadFile(target)
		if exists && (e != nil || string(b) != expected) || !exists && !os.IsNotExist(e) {
			t.Fatalf("unexpected destination: %q %v", b, e)
		}
		files, e := os.ReadDir(folder)
		if e != nil {
			t.Fatal(e)
		}
		want := 0
		if exists {
			want = 1
		}
		if len(files) != want {
			t.Fatalf("unexpected partial files: %v", files)
		}
	}
	if err := run(bytes.NewReader([]byte("abc")), 3, nil); err != nil {
		t.Fatal(err)
	}
	assert("abc", true)
	if err := run(bytes.NewReader([]byte("new")), 3, nil); err == nil {
		t.Fatal("collision accepted")
	}
	assert("abc", true)
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct {
		r io.Reader
		n uint64
	}{
		{bytes.NewReader([]byte("x")), 2},
		{bytes.NewReader([]byte("extra")), 2},
		{portableReaderFunc(func([]byte) (int, error) { return 0, errors.New("device disconnected") }), 1},
		{portableReaderFunc(func([]byte) (int, error) { return 0, nil }), 1},
	} {
		if err := run(v.r, v.n, nil); err == nil {
			t.Fatal("bad stream accepted")
		}
		assert("", false)
	}
	job := newLiveFileProgress(0, model.LiveFilePlan{Op: "portable-copy", Sources: []string{"id"}})
	job.Tracker.EnableTracking()
	if !job.Tracker.RequestCancel() {
		t.Fatal("cancel unavailable")
	}
	if err := run(bytes.NewReader([]byte("cancel")), 6, job); err == nil {
		t.Fatal("cancel ignored")
	}
	assert("", false)
	if err := run(portableReaderFunc(func(b []byte) (int, error) {
		if err := os.WriteFile(target, []byte("other process"), 0600); err != nil {
			return 0, err
		}
		b[0] = 'x'
		return 1, io.EOF
	}), 1, nil); err == nil {
		t.Fatal("racing destination overwritten")
	}
	assert("other process", true)
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := run(bytes.NewReader(nil), 0, nil); err != nil {
		t.Fatal(err)
	}
	assert("", true)
	for _, n := range []string{"../escape", `folder\file`, "NUL.txt", "file:ads", "file."} {
		if portableSafeName(n) {
			t.Fatalf("unsafe name accepted %q", n)
		}
	}
}
