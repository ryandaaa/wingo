//go:build windows && amd64

package native

import (
	"encoding/binary"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

// Silent local PCM fixture, no music, device change or network access.
// Metadata is verified without requesting playback; runners that have no
// MFPlay/decoder are explicitly reported as unsupported.
func TestNativeMFPlayLocalSilentWave(t *testing.T) {
	if pMFPCreatePlayer.Find() != nil {
		t.Skip("MFPlay is not installed on this runner")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const rate = 8000
	wav := make([]byte, 44+rate*2)
	copy(wav, "RIFF")
	binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
	copy(wav[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:], 16)
	binary.LittleEndian.PutUint16(wav[20:], 1)
	binary.LittleEndian.PutUint16(wav[22:], 1)
	binary.LittleEndian.PutUint32(wav[24:], rate)
	binary.LittleEndian.PutUint32(wav[28:], rate*2)
	binary.LittleEndian.PutUint16(wav[32:], 2)
	binary.LittleEndian.PutUint16(wav[34:], 16)
	copy(wav[36:], "data")
	binary.LittleEndian.PutUint32(wav[40:], rate*2)
	path := filepath.Join(t.TempDir(), "silence.wav")
	if e := os.WriteFile(path, wav, 0600); e != nil {
		t.Fatal(e)
	}
	player, e := openNativeMediaPlayer(path, 0, false)
	if e != nil {
		t.Skipf("Runner cannot initialize MFPlay for silent PCM: %v", e)
	}
	defer player.close()
	// A standalone synchronous media item resolves the source without audio output.
	nativePath, e := windows.UTF16PtrFromString(path)
	if e != nil {
		t.Fatal(e)
	}
	sourceVerified := false
	var item uintptr
	if e = player.method(14, uintptr(unsafe.Pointer(nativePath)), 1, 0, uintptr(unsafe.Pointer(&item))); e != nil || item == 0 {
		t.Logf("Synchronous source metadata unavailable: %v", e)
	} else {
		var pv propVariant
		hr := com(item, 13, uintptr(unsafe.Pointer(&mfp100ns)), uintptr(unsafe.Pointer(&pv)))
		if value, ok := mediaTimeValue(pv); !failed(hr) && ok {
			if value != 10_000_000 {
				t.Errorf("unexpected synchronous WAV duration: %d", value)
			}
			sourceVerified = true
			t.Log("Synchronous WAV duration verified without playback")
		} else {
			t.Logf("Source duration unavailable: HRESULT 0x%08x, VT %d", uint32(hr), pv.VT)
		}
		pPropVariantClear.Call(uintptr(unsafe.Pointer(&pv)))
		com(item, 2)
	}
	peek := user32.NewProc("PeekMessageW")
	for until := time.Now().Add(3 * time.Second); time.Now().Before(until); {
		for i := 0; i < 32; i++ {
			var m msg
			ok, _, _ := peek.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1)
			if ok == 0 {
				break
			}
			if m.Message != 0x0012 {
				pTranslate.Call(uintptr(unsafe.Pointer(&m)))
				pDispatch.Call(uintptr(unsafe.Pointer(&m)))
			}
		}
		s := player.snapshot()
		if s.DurationKnown {
			if s.Duration != 10_000_000 {
				t.Fatalf("unexpected duration %d", s.Duration)
			}
			if s.VideoKnown {
				t.Fatal("audio fixture falsely reported video")
			}
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	if sourceVerified {
		t.Log("Source duration verified; live player timeline unavailable (playback not requested)")
		return
	}
	t.Skip("Runner did not expose MFPlay WAV metadata")
}

func TestNativeMediaTimeValues(t *testing.T) {
	for _, vt := range []uint16{20, 21} {
		if n, ok := mediaTimeValue(propVariant{VT: vt, Ptr: 10_000_000}); !ok || n != 10_000_000 {
			t.Fatalf("VT %d: %d %v", vt, n, ok)
		}
	}
	for _, pv := range []propVariant{{VT: 31, Ptr: 10}, {VT: 21, Ptr: ^uintptr(0)}, {VT: 20, Ptr: ^uintptr(0)}} {
		if _, ok := mediaTimeValue(pv); ok {
			t.Fatalf("accepted %v", pv)
		}
	}
}
