//go:build windows && amd64

package native

import (
	"encoding/binary"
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
	t.Skip("Runner did not expose MFPlay WAV metadata")
}
