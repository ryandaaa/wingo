//go:build windows && amd64

package native

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Media Foundation GUIDs and vtable offsets verified against Microsoft
// WinSDK RecompiledIdlHeaders mfapi.h, mfobjects.h, mfreadwrite.h.
var (
	mfMajorType              = windows.GUID{Data1: 0x48eba18e, Data2: 0xf8c9, Data3: 0x4687, Data4: [8]byte{0xbf, 0x11, 0x0a, 0x74, 0xc9, 0xf9, 0x6a, 0x8f}}
	mfSubtype                = windows.GUID{Data1: 0xf7e34c9a, Data2: 0x42e8, Data3: 0x4714, Data4: [8]byte{0xb7, 0x4b, 0xcb, 0x29, 0xd7, 0x2c, 0x35, 0xe5}}
	mfFrameSize              = windows.GUID{Data1: 0x1652c33d, Data2: 0xd6b2, Data3: 0x4012, Data4: [8]byte{0xb8, 0x34, 0x72, 0x03, 0x08, 0x49, 0xa3, 0x7d}}
	mfFrameRate              = windows.GUID{Data1: 0xc459a2e8, Data2: 0x3d2c, Data3: 0x4e44, Data4: [8]byte{0xb1, 0x32, 0xfe, 0xe5, 0x15, 0x6c, 0x7b, 0xb0}}
	mfPixelAspectRatio       = windows.GUID{Data1: 0xc6376a1e, Data2: 0x8d0a, Data3: 0x4027, Data4: [8]byte{0xbe, 0x45, 0x6d, 0x9a, 0x0a, 0xd3, 0x9b, 0xb6}}
	mfInterlaceMode          = windows.GUID{Data1: 0xe2724bb8, Data2: 0xe676, Data3: 0x4806, Data4: [8]byte{0xb4, 0xb2, 0xa8, 0xd6, 0xef, 0xb4, 0x4c, 0xcd}}
	mfAvgBitrate             = windows.GUID{Data1: 0x20332624, Data2: 0xfb0d, Data3: 0x4d9e, Data4: [8]byte{0xbd, 0x0d, 0xcb, 0xf6, 0x78, 0x6c, 0x10, 0x2e}}
	mfDefaultStride          = windows.GUID{Data1: 0x644b4e48, Data2: 0x1e02, Data3: 0x4516, Data4: [8]byte{0xb0, 0xeb, 0xc0, 0x1c, 0xa9, 0xd4, 0x9a, 0xc6}}
	mfMpeg2Profile           = windows.GUID{Data1: 0xad76a80b, Data2: 0x2d5c, Data3: 0x4e0b, Data4: [8]byte{0xb3, 0x75, 0x64, 0xe5, 0x20, 0x13, 0x70, 0x36}}
	mfAudioBitsPerSample     = windows.GUID{Data1: 0xf2deb57f, Data2: 0x40fa, Data3: 0x4764, Data4: [8]byte{0xaa, 0x33, 0xed, 0x4f, 0x2d, 0x1f, 0xf6, 0x69}}
	mfAudioSamplesPerSecond  = windows.GUID{Data1: 0x5faeeae7, Data2: 0x0290, Data3: 0x4c31, Data4: [8]byte{0x9e, 0x8a, 0xc5, 0x34, 0xf6, 0x8d, 0x9d, 0xba}}
	mfAudioNumChannels       = windows.GUID{Data1: 0x37e48bf5, Data2: 0x645e, Data3: 0x4c5b, Data4: [8]byte{0x89, 0xde, 0xad, 0xa9, 0xe2, 0x9b, 0x69, 0x6a}}
	mfAudioAvgBytesPerSecond = windows.GUID{Data1: 0x1aab75c8, Data2: 0xcfef, Data3: 0x451c, Data4: [8]byte{0xab, 0x95, 0xac, 0x03, 0x4b, 0x8e, 0x17, 0x31}}
	mfAudioBlockAlignment    = windows.GUID{Data1: 0x322de230, Data2: 0x9eeb, Data3: 0x43bd, Data4: [8]byte{0xab, 0x7a, 0xff, 0x41, 0x22, 0x51, 0x54, 0x1d}}
	mfPlat                   = windows.NewLazySystemDLL("mfplat.dll")
	mfRead                   = windows.NewLazySystemDLL("mfreadwrite.dll")
	pMFStartup               = mfPlat.NewProc("MFStartup")
	pMFShutdown              = mfPlat.NewProc("MFShutdown")
	pMFMediaType             = mfPlat.NewProc("MFCreateMediaType")
	pMFSample                = mfPlat.NewProc("MFCreateSample")
	pMFBuffer                = mfPlat.NewProc("MFCreateMemoryBuffer")
	pMFSink                  = mfRead.NewProc("MFCreateSinkWriterFromURL")
)

func mediaFourCC(v uint32) windows.GUID {
	return windows.GUID{Data1: v, Data3: 0x10, Data4: [8]byte{0x80, 0, 0, 0xaa, 0, 0x38, 0x9b, 0x71}}
}
func mfError(label string, hr uintptr) error {
	if failed(hr) {
		return fmt.Errorf("%s (0x%08x)", label, uint32(hr))
	}
	return nil
}
func mfGUID(obj uintptr, key, value windows.GUID) error {
	hr := com(obj, 24, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&value)))
	runtime.KeepAlive(key)
	runtime.KeepAlive(value)
	return mfError("Set media GUID", hr)
}
func mfU32(obj uintptr, key windows.GUID, value uint32) error {
	hr := com(obj, 21, uintptr(unsafe.Pointer(&key)), uintptr(value))
	runtime.KeepAlive(key)
	return mfError("Set media integer", hr)
}
func mfU64(obj uintptr, key windows.GUID, value uint64) error {
	hr := com(obj, 22, uintptr(unsafe.Pointer(&key)), uintptr(value))
	runtime.KeepAlive(key)
	return mfError("Set media ratio", hr)
}
func mfKind(major, sub uint32) (uintptr, error) {
	var obj uintptr
	hr, _, _ := pMFMediaType.Call(uintptr(unsafe.Pointer(&obj)))
	if e := mfError("Create Media Foundation type", hr); e != nil || obj == 0 {
		if e == nil {
			e = errors.New("Media type unavailable")
		}
		return 0, e
	}
	e := mfGUID(obj, mfMajorType, mediaFourCC(major))
	if e == nil {
		e = mfGUID(obj, mfSubtype, mediaFourCC(sub))
	}
	if e != nil {
		com(obj, 2)
		return 0, e
	}
	return obj, nil
}
func mfPicture(sub uint32, w, h int, encoded bool) (uintptr, error) {
	obj, e := mfKind(0x73646976, sub)
	if e != nil {
		return 0, e
	}
	fail := func(e error) (uintptr, error) { com(obj, 2); return 0, e }
	for _, v := range []struct {
		k windows.GUID
		v uint64
	}{{mfFrameSize, uint64(w)<<32 | uint64(h)}, {mfFrameRate, uint64(model.RecordFPS)<<32 | 1}, {mfPixelAspectRatio, 1<<32 | 1}} {
		if e = mfU64(obj, v.k, v.v); e != nil {
			return fail(e)
		}
	}
	if e = mfU32(obj, mfInterlaceMode, 2); e != nil {
		return fail(e)
	}
	if encoded {
		if e = mfU32(obj, mfAvgBitrate, model.RecordingBitrate(w, h)); e != nil {
			return fail(e)
		}
		if e = mfU32(obj, mfMpeg2Profile, 77); e != nil {
			return fail(e)
		}
	} else if e = mfU32(obj, mfDefaultStride, uint32(w*4)); e != nil {
		return fail(e)
	}
	return obj, nil
}
func mfAudioType(encoded bool) (uintptr, error) {
	sub := uint32(1)
	if encoded {
		sub = 0x1610
	}
	obj, e := mfKind(0x73647561, sub)
	if e != nil {
		return 0, e
	}
	attrs := []struct {
		k windows.GUID
		v uint32
	}{{mfAudioBitsPerSample, 16}, {mfAudioSamplesPerSecond, model.RecordAudioHz}, {mfAudioNumChannels, 2}}
	if encoded {
		attrs = append(attrs, struct {
			k windows.GUID
			v uint32
		}{mfAudioAvgBytesPerSecond, 20000})
	} else {
		attrs = append(attrs, struct {
			k windows.GUID
			v uint32
		}{mfAudioBlockAlignment, 4}, struct {
			k windows.GUID
			v uint32
		}{mfAudioAvgBytesPerSecond, model.RecordAudioHz * 4})
	}
	for _, v := range attrs {
		if e = mfU32(obj, v.k, v.v); e != nil {
			com(obj, 2)
			return 0, e
		}
	}
	return obj, nil
}

type mp4Writer struct {
	writer             uintptr
	video, audio       uint32
	withAudio, started bool
	width, height      int
}

func (m *mp4Writer) close() {
	if m.writer != 0 {
		com(m.writer, 2)
		m.writer = 0
	}
	if m.started {
		pMFShutdown.Call()
		m.started = false
	}
}
func newMP4Writer(path string, w, h int, withAudio bool) (*mp4Writer, error) {
	for _, p := range []*windows.LazyProc{pMFStartup, pMFShutdown, pMFMediaType, pMFSample, pMFBuffer, pMFSink} {
		if p.Find() != nil {
			return nil, errors.New("Windows Media Foundation is unavailable")
		}
	}
	hr, _, _ := pMFStartup.Call(0x20070, 1)
	if e := mfError("Start Media Foundation", hr); e != nil {
		return nil, e
	}
	m := &mp4Writer{started: true, width: w, height: h, withAudio: withAudio}
	fail := func(e error) (*mp4Writer, error) { m.close(); return nil, e }
	url, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return fail(e)
	}
	hr, _, _ = pMFSink.Call(uintptr(unsafe.Pointer(url)), 0, 0, uintptr(unsafe.Pointer(&m.writer)))
	if e = mfError("Create MP4 writer", hr); e != nil || m.writer == 0 {
		if e == nil {
			e = errors.New("MP4 writer unavailable")
		}
		return fail(e)
	}
	// Input BGRX with a positive stride is top-down; H.264 Main output.
	coded, e := mfPicture(0x34363248, w, h, true)
	if e != nil {
		return fail(e)
	}
	defer com(coded, 2)
	if e = mfError("Add H.264 stream", com(m.writer, 3, coded, uintptr(unsafe.Pointer(&m.video)))); e != nil {
		return fail(e)
	}
	raw, e := mfPicture(22, w, h, false)
	if e != nil {
		return fail(e)
	}
	defer com(raw, 2)
	if e = mfError("Set RGB32 input", com(m.writer, 4, uintptr(m.video), raw, 0)); e != nil {
		return fail(e)
	}
	if withAudio {
		coded, e := mfAudioType(true)
		if e != nil {
			return fail(e)
		}
		defer com(coded, 2)
		if e = mfError("Add AAC audio stream", com(m.writer, 3, coded, uintptr(unsafe.Pointer(&m.audio)))); e != nil {
			return fail(e)
		}
		raw, e := mfAudioType(false)
		if e != nil {
			return fail(e)
		}
		defer com(raw, 2)
		if e = mfError("Set PCM input", com(m.writer, 4, uintptr(m.audio), raw, 0)); e != nil {
			return fail(e)
		}
	}
	if e = mfError("Begin writing MP4", com(m.writer, 5)); e != nil {
		return fail(e)
	}
	return m, nil
}
func (m *mp4Writer) write(stream uint32, data []byte, at, duration int64) error {
	if len(data) == 0 || at < 0 || duration <= 0 {
		return errors.New("Invalid recording sample")
	}
	var buf uintptr
	hr, _, _ := pMFBuffer.Call(uintptr(len(data)), uintptr(unsafe.Pointer(&buf)))
	if e := mfError("Allocate media buffer", hr); e != nil {
		return e
	}
	if buf == 0 {
		return errors.New("Media buffer unavailable")
	}
	defer com(buf, 2)
	var dst uintptr
	var capacity uint32
	if e := mfError("Lock media buffer", com(buf, 3, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&capacity)), 0)); e != nil {
		return e
	}
	if dst == 0 || uint64(capacity) < uint64(len(data)) {
		com(buf, 4)
		return errors.New("Invalid media buffer capacity")
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(dst)), len(data)), data)
	if e := mfError("Unlock media buffer", com(buf, 4)); e != nil {
		return e
	}
	if e := mfError("Size media buffer", com(buf, 6, uintptr(len(data)))); e != nil {
		return e
	}
	var sample uintptr
	hr, _, _ = pMFSample.Call(uintptr(unsafe.Pointer(&sample)))
	if e := mfError("Create media sample", hr); e != nil {
		return e
	}
	if sample == 0 {
		return errors.New("Media sample unavailable")
	}
	defer com(sample, 2)
	if e := mfError("Attach sample buffer", com(sample, 42, buf)); e != nil {
		return e
	}
	if e := mfError("Set media time", com(sample, 36, uintptr(at))); e != nil {
		return e
	}
	if e := mfError("Set media duration", com(sample, 38, uintptr(duration))); e != nil {
		return e
	}
	return mfError("Write recording sample", com(m.writer, 6, uintptr(stream), sample))
}
func (m *mp4Writer) frame(data []byte, at, duration int64) error {
	if len(data) != m.width*m.height*4 {
		return errors.New("Invalid recording frame dimensions")
	}
	return m.write(m.video, data, at, duration)
}
func (m *mp4Writer) pcm(data []byte, from int64) error {
	if !m.withAudio || len(data) == 0 {
		return nil
	}
	if len(data)%4 != 0 {
		return errors.New("Invalid PCM packet")
	}
	at := func(n int64) int64 { return n * 10_000_000 / model.RecordAudioHz }
	return m.write(m.audio, data, at(from), at(from+int64(len(data)/4))-at(from))
}
func (m *mp4Writer) finish() error {
	e := mfError("Finalize MP4", com(m.writer, 11))
	m.close()
	return e
}
