//go:build windows && amd64

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Opt-in executable test uses only synthetic color frames and silent PCM,
// never the real desktop or microphone. Cross-compilation alone does not run it.
func TestMediaFoundationSyntheticMP4(t *testing.T) {
	if os.Getenv("WINGO_TEST_MEDIA_FOUNDATION") != "1" {
		t.Skip("requires native Windows Media Foundation")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 0)
	if failed(hr) {
		t.Fatalf("COM 0x%x", hr)
	}
	defer pCoUninitialize.Call()
	path := filepath.Join(t.TempDir(), "Synthetic.mp4")
	w, e := newMP4Writer(path, 320, 180, true)
	if e != nil {
		t.Fatal(e)
	}
	defer w.close()
	frame := make([]byte, 320*180*4)
	for i := 0; i < 30; i++ {
		for j := 0; j < len(frame); j += 4 {
			frame[j] = byte(i * 7)
			frame[j+1] = 80
			frame[j+2] = 160
			frame[j+3] = 0
		}
		at := int64(i) * 10_000_000 / 30
		if e = w.frame(frame, at, int64(i+1)*10_000_000/30-at); e != nil {
			t.Fatal(e)
		}
		if e = w.pcm(make([]byte, 1600*4), int64(i)*1600); e != nil {
			t.Fatal(e)
		}
	}
	if e = w.finish(); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if e = model.ValidateRecordingMP4(f, st.Size()); e != nil {
		t.Fatal(e)
	}
}
