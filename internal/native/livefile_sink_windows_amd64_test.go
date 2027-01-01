//go:build windows && amd64

package native

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

func TestNativeFileProgressSinkABI(t *testing.T) {
	job := newLiveFileProgress(0, model.LiveFilePlan{Op: "copy", Sources: []string{"example"}})
	sink := newFileProgressSink(job)
	if sink == 0 {
		t.Fatal("allocation")
	}
	defer sinkRelease(sink)
	var obj uintptr
	for _, iid := range []windows.GUID{iidFileProgressSink, iidCallbackUnknown, iidCallbackAgile} {
		if failed(com(sink, 0, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&obj)))) || obj != sink {
			t.Fatal("QueryInterface")
		}
		if n := com(obj, 2); n != 1 {
			t.Fatal("reference count", n)
		}
	}
	job.Tracker.EnableTracking()
	if hr := com(sink, 15, 100, 25); failed(hr) {
		t.Fatal("progress callback")
	}
	if v := job.Tracker.Snapshot(); v.WorkDone != 25 || v.WorkTotal != 100 {
		t.Fatal(v)
	}
	if !job.Tracker.RequestCancel() {
		t.Fatal("cancel request")
	}
	if hr := com(sink, 7, 0, 0, 0, 0); uint32(hr) != 0x80004004 {
		t.Fatal("PreMove did not cancel")
	}
	if hr := com(sink, 15, 100, 30); uint32(hr) != 0x80004004 {
		t.Fatal("progress did not cancel")
	}
	com(sink, 4, 0x80004004)
	job.Tracker.MarkAborted()
	if v := job.complete(nil); !v.Aborted || v.AllConfirmed() {
		t.Fatal(v)
	}
}
func TestNativeLiveFileProgressTemporaryCopy(t *testing.T) {
	if os.Getenv("WINGO_TEST_NATIVE_FILES") != "1" {
		t.Skip("requires opt-in Windows temporary-file QA")
	}
	root := t.TempDir()
	src := filepath.Join(root, "example.txt")
	dst := filepath.Join(root, "copy")
	if err := os.WriteFile(src, []byte("temporary QA"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dst, 0700); err != nil {
		t.Fatal(err)
	}
	p := model.LiveFilePlan{Root: root, Op: "copy", Sources: []string{src}, Destination: dst}
	job := newLiveFileProgress(0, p)
	err := runLiveFileOperation(0, p, job)
	v := job.complete(err)
	if err != nil {
		t.Fatal(err)
	}
	if !v.Tracking || !v.FinishedCallback || !v.AllConfirmed() {
		t.Fatal("copy outcome was not fully verified", v)
	}
	if got, err := os.ReadFile(filepath.Join(dst, "example.txt")); err != nil || string(got) != "temporary QA" {
		t.Fatal("copy content", err)
	}
}
