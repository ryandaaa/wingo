//go:build windows && amd64

package native

// Direct2D is the presentation backend. Current shapes and font layout are
// shared with the offline renderer; move primitives to D2D/DirectWrite after
// visual baselines are established. A failed device/target falls back to GDI.
import (
	"golang.org/x/sys/windows"
	"math"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

var pD2DFactory = windows.NewLazySystemDLL("d2d1.dll").NewProc("D2D1CreateFactory")
var iidD2DFactory = windows.GUID{Data1: 0x06152247, Data2: 0x6f50, Data3: 0x465a, Data4: [8]byte{0x92, 0x45, 0x11, 0x8b, 0xfd, 0x3b, 0x60, 0x07}}

type d2dTargetProps struct {
	Type, Format, Alpha uint32
	DpiX, DpiY          float32
	Usage, MinLevel     uint32
}
type d2dBitmapProps struct {
	Format, Alpha uint32
	DpiX, DpiY    float32
}
type d2dRect struct{ Left, Top, Right, Bottom float32 }
type d2dPresenter struct {
	factory, target, bitmap uintptr
	w, h                    int
	disabled                bool
}

//go:uintptrescapes
func com(obj uintptr, slot int, args ...uintptr) uintptr {
	vt := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vt + uintptr(slot)*unsafe.Sizeof(uintptr(0))))
	a := append([]uintptr{obj}, args...)
	r, _, _ := syscall.SyscallN(fn, a...)
	return r
}
func failed(hr uintptr) bool { return int32(hr) < 0 }
func (d *d2dPresenter) releaseTarget() {
	if d.bitmap != 0 {
		com(d.bitmap, 2)
		d.bitmap = 0
	}
	if d.target != 0 {
		com(d.target, 2)
		d.target = 0
	}
	d.w, d.h = 0, 0
}
func (d *d2dPresenter) close() {
	d.releaseTarget()
	if d.factory != 0 {
		com(d.factory, 2)
		d.factory = 0
	}
}
func (d *d2dPresenter) present(hdc uintptr, w, h int, px []byte, changed bool) bool {
	if d.disabled || os.Getenv("WINGO_GDI") == "1" || len(px) == 0 {
		return false
	}
	if d.factory == 0 {
		if pD2DFactory.Find() != nil {
			d.disabled = true
			return false
		}
		hr, _, _ := pD2DFactory.Call(0, uintptr(unsafe.Pointer(&iidD2DFactory)), 0, uintptr(unsafe.Pointer(&d.factory)))
		if failed(hr) || d.factory == 0 {
			d.disabled = true
			return false
		}
	}
	if d.target == 0 {
		// D2D1_RENDER_TARGET_PROPERTIES / BGRA8, alpha ignored, physical pixels.
		props := d2dTargetProps{Format: 87, Alpha: 3, DpiX: 96, DpiY: 96}
		if failed(com(d.factory, 16, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&d.target)))) || d.target == 0 {
			d.releaseTarget()
			d.disabled = true
			return false
		}
	}
	r := rect{R: int32(w), B: int32(h)}
	// ID2D1DCRenderTarget::BindDC (57).
	if failed(com(d.target, 57, hdc, uintptr(unsafe.Pointer(&r)))) {
		d.releaseTarget()
		return false
	}
	if d.bitmap == 0 || d.w != w || d.h != h {
		if d.bitmap != 0 {
			com(d.bitmap, 2)
			d.bitmap = 0
		}
		p := d2dBitmapProps{Format: 87, Alpha: 3, DpiX: 96, DpiY: 96}
		size := uintptr(uint64(uint32(w)) | uint64(uint32(h))<<32)
		if failed(com(d.target, 4, size, uintptr(unsafe.Pointer(&px[0])), uintptr(w*4), uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&d.bitmap)))) || d.bitmap == 0 {
			d.releaseTarget()
			return false
		}
		d.w, d.h = w, h
	} else if changed {
		if failed(com(d.bitmap, 10, 0, uintptr(unsafe.Pointer(&px[0])), uintptr(w*4))) {
			d.releaseTarget()
			return false
		}
	}
	bounds := d2dRect{Right: float32(w), Bottom: float32(h)}
	com(d.target, 48)
	com(d.target, 26, d.bitmap, uintptr(unsafe.Pointer(&bounds)), uintptr(math.Float32bits(1)), 0, 0)
	hr := com(d.target, 49, 0, 0)
	runtime.KeepAlive(px)
	if failed(hr) {
		d.releaseTarget()
		return false
	}
	return true
}
