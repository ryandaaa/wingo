//go:build windows && amd64

package native

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var pMFPCreatePlayer = windows.NewLazySystemDLL("mfplay.dll").NewProc("MFPCreateMediaPlayer")
var mfp100ns windows.GUID // MFP_POSITIONTYPE_100NS is GUID_NULL
type nativeMediaPlayer struct {
	ptr      uintptr
	comOwned bool
}

func validateLocalPlayerPath(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || !model.IsPlayerMedia(path) || len(path) > 4096 || strings.ContainsRune(path, 0) || strings.ContainsAny(filepath.Base(path), ":*?<>|") {
		return errors.New("Choose an ordinary local audio or video file")
	}
	root, _, e := openLocalIndexRoot(filepath.Dir(path))
	if e != nil {
		return errors.New("Choose an ordinary local audio or video file")
	}
	defer root.Close()
	info, e := root.Lstat(filepath.Base(path))
	if e != nil || !info.Mode().IsRegular() || !model.IndexItemAllowed(info) || info.Size() <= 0 {
		return errors.New("Media file is unavailable")
	}
	return nil
}

// Deliberately lazy system DLL resolution, so unavailable playback never
// prevents the shell or other built-ins from starting. Caller owns its COM
// apartment and message pump for the player's lifetime.
func openNativeMediaPlayer(path string, hwnd uintptr, autoplay bool) (*nativeMediaPlayer, error) {
	if e := validateLocalPlayerPath(path); e != nil {
		return nil, e
	}
	if pMFPCreatePlayer.Find() != nil {
		return nil, errors.New("Windows Media Foundation player unavailable")
	}
	p := &nativeMediaPlayer{}
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		return nil, errors.New("Could not initialize Windows media player")
	}
	p.comOwned = true
	nativePath, e := windows.UTF16PtrFromString(path)
	if e != nil {
		p.close()
		return nil, e
	}
	var play uintptr
	if autoplay {
		play = 1
	}
	hr, _, _ = pMFPCreatePlayer.Call(uintptr(unsafe.Pointer(nativePath)), play, 0, 0, hwnd, uintptr(unsafe.Pointer(&p.ptr)))
	if failed(hr) || p.ptr == 0 {
		p.close()
		return nil, fmt.Errorf("Windows could not open this media file (0x%08x)", uint32(hr))
	}
	return p, nil
}
func (p *nativeMediaPlayer) close() {
	if p == nil {
		return
	}
	if p.ptr != 0 {
		com(p.ptr, 38)
		com(p.ptr, 2)
		p.ptr = 0
	}
	if p.comOwned {
		pCoUninitialize.Call()
		p.comOwned = false
	}
}
func (p *nativeMediaPlayer) method(slot int, args ...uintptr) error {
	if p == nil || p.ptr == 0 {
		return errors.New("No media player")
	}
	if hr := com(p.ptr, slot, args...); failed(hr) {
		return fmt.Errorf("Media operation failed (0x%08x)", uint32(hr))
	}
	return nil
}
func (p *nativeMediaPlayer) play() error  { return p.method(3) }
func (p *nativeMediaPlayer) pause() error { return p.method(4) }
func (p *nativeMediaPlayer) stop() error  { return p.method(5) }
func (p *nativeMediaPlayer) seek(position int64) error {
	if position < 0 {
		return errors.New("Invalid seek position")
	}
	pv := propVariant{VT: 20, Ptr: uintptr(position)}
	return p.method(7, uintptr(unsafe.Pointer(&mfp100ns)), uintptr(unsafe.Pointer(&pv)))
}
func (p *nativeMediaPlayer) volume(v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
		return errors.New("Invalid volume")
	}
	return p.method(20, uintptr(math.Float32bits(float32(v))))
}
func (p *nativeMediaPlayer) mute(v bool) error {
	n := uintptr(0)
	if v {
		n = 1
	}
	return p.method(24, n)
}
func (p *nativeMediaPlayer) updateVideo() error { return p.method(32) }
func (p *nativeMediaPlayer) durationSlot(slot int) (int64, bool) {
	var pv propVariant
	e := p.method(slot, uintptr(unsafe.Pointer(&mfp100ns)), uintptr(unsafe.Pointer(&pv)))
	defer pPropVariantClear.Call(uintptr(unsafe.Pointer(&pv)))
	if e != nil {
		return 0, false
	}
	return mediaTimeValue(pv)
}

// Windows can return VT_UI8 for 100ns durations, observed on the actual
// Windows runner even though the MFPlay example uses a signed LARGE_INTEGER.
// Never accept other types or a timestamp outside signed 64-bit range.
func mediaTimeValue(pv propVariant) (int64, bool) {
	if (pv.VT != 20 && pv.VT != 21) || uint64(pv.Ptr) > math.MaxInt64 {
		return 0, false
	}
	return int64(pv.Ptr), true
}

// Only use the actual currently installed media item, never the duration
// of a preloaded or unrelated path, when the live player omits duration.
func (p *nativeMediaPlayer) itemDuration() (int64, bool) {
	var item uintptr
	if e := p.method(18, uintptr(unsafe.Pointer(&item))); e != nil || item == 0 {
		return 0, false
	}
	defer com(item, 2)
	var pv propVariant
	hr := com(item, 13, uintptr(unsafe.Pointer(&mfp100ns)), uintptr(unsafe.Pointer(&pv)))
	defer pPropVariantClear.Call(uintptr(unsafe.Pointer(&pv)))
	if failed(hr) {
		return 0, false
	}
	return mediaTimeValue(pv)
}
func (p *nativeMediaPlayer) snapshot() model.PlayerSnapshot {
	var s model.PlayerSnapshot
	var state uint32
	if p.method(13, uintptr(unsafe.Pointer(&state))) != nil || state > uint32(model.PlayerShutdown) {
		return s
	}
	s.State, s.Known = model.PlayerMediaState(state), true
	if s.State == model.PlayerEmpty || s.State == model.PlayerShutdown {
		return s
	}
	s.Position, s.PositionKnown = p.durationSlot(8)
	s.Duration, s.DurationKnown = p.durationSlot(9)
	if !s.DurationKnown || s.Duration <= 0 {
		s.Duration, s.DurationKnown = p.itemDuration()
	}
	if s.Duration <= 0 {
		s.DurationKnown = false
	}
	var video, ar struct{ X, Y int32 }
	if p.method(25, uintptr(unsafe.Pointer(&video)), uintptr(unsafe.Pointer(&ar))) == nil && video.X > 0 && video.Y > 0 && video.X <= 32768 && video.Y <= 32768 {
		s.VideoKnown = true
		s.Width = video.X
		s.Height = video.Y
	}
	var v float32
	if p.method(19, uintptr(unsafe.Pointer(&v))) == nil && v >= 0 && v <= 1 {
		s.VolumeKnown = true
		s.Volume = float64(v)
	}
	var muted int32
	if p.method(23, uintptr(unsafe.Pointer(&muted))) == nil {
		s.MutedKnown = true
		s.Muted = muted != 0
	}
	return s
}
