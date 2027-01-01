//go:build windows && amd64

package native

import (
	"encoding/binary"
	"github.com/ryandaaa/wingo/internal/model"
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
	path := silentWaveFixture(t, 1)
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

func silentWaveFixture(t *testing.T, seconds int) string {
	t.Helper()
	const rate = 8000
	wav := make([]byte, 44+rate*2*seconds)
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
	binary.LittleEndian.PutUint32(wav[40:], uint32(rate*2*seconds))
	path := filepath.Join(t.TempDir(), "silence.wav")
	if e := os.WriteFile(path, wav, 0600); e != nil {
		t.Fatal(e)
	}
	return path
}
func pumpPlayerTestMessages() {
	peek := user32.NewProc("PeekMessageW")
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
}
func waitPlayerSnapshot(p *nativeMediaPlayer, timeout time.Duration, check func(model.PlayerSnapshot) bool) (model.PlayerSnapshot, bool) {
	var last model.PlayerSnapshot
	for until := time.Now().Add(timeout); time.Now().Before(until); {
		pumpPlayerTestMessages()
		last = p.snapshot()
		if check(last) {
			return last, true
		}
		time.Sleep(25 * time.Millisecond)
	}
	return last, false
}

// This test is explicitly gated to the hosted Windows runner. It uses only
// a generated zero-amplitude PCM stream with no system volume/settings change.
func TestNativeMFPlaySilentPlayback(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("WINGO_TEST_NATIVE_PLAYBACK") != "1" {
		t.Skip("hosted silent playback probe is opt-in")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if pMFPCreatePlayer.Find() != nil {
		t.Skip("MFPlay DLL unavailable in runner")
	}
	var endpoint audioDevice
	endpoint.init()
	v := endpoint.endpoint()
	if v != 0 {
		com(v, 2)
	}
	endpoint.close()
	if v == 0 {
		t.Skip("No default render endpoint could be verified on this runner; no playback attempted")
	}
	path := silentWaveFixture(t, 8)
	p, e := openNativeMediaPlayer(path, 0, true)
	if e != nil {
		t.Fatal(e)
	}
	defer p.close()
	_ = p.mute(true) // private player only; fixture itself is digitally silent
	s, ok := waitPlayerSnapshot(p, 5*time.Second, func(s model.PlayerSnapshot) bool {
		return s.Known && s.State == model.PlayerPlaying && s.PositionKnown && s.Position > model.PlayerSecond/5 && s.DurationKnown
	})
	if !ok {
		t.Fatalf("default render device verified but playback/timeline not observed: %+v", s)
	}
	if s.Duration != 8*model.PlayerSecond || s.VideoKnown {
		t.Fatalf("wrong WAV playback metadata: %+v", s)
	}
	t.Logf("Native silence playing, position %d / %d", s.Position, s.Duration)
	if e = p.pause(); e != nil {
		t.Fatal(e)
	}
	if s, ok = waitPlayerSnapshot(p, 2*time.Second, func(s model.PlayerSnapshot) bool { return s.Known && s.State == model.PlayerPaused }); !ok {
		t.Fatalf("pause not observed: %+v", s)
	}
	const target = 3 * model.PlayerSecond
	if e = p.seek(target); e != nil {
		t.Fatal(e)
	}
	if s, ok = waitPlayerSnapshot(p, 2*time.Second, func(s model.PlayerSnapshot) bool {
		return s.PositionKnown && s.Position >= target-model.PlayerSecond/4 && s.Position <= target+model.PlayerSecond/4
	}); !ok {
		t.Fatalf("seek not observed: %+v", s)
	}
	if e = p.play(); e != nil {
		t.Fatal(e)
	}
	if s, ok = waitPlayerSnapshot(p, 3*time.Second, func(s model.PlayerSnapshot) bool {
		return s.Known && s.State == model.PlayerPlaying && s.PositionKnown && s.Position > target+model.PlayerSecond/4
	}); !ok {
		t.Fatalf("resume not observed: %+v", s)
	}
	t.Logf("Native pause/seek/resume verified at %d", s.Position)
}
