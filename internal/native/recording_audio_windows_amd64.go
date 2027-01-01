//go:build windows && amd64

package native

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// IAudioClient and IAudioCaptureClient ABI checked against Microsoft
// audioclient.h. Only explicitly enabled tracks are opened. No device
// settings are modified, and capture stops during Pause and on every exit.
var recAudioClientIID = windows.GUID{Data1: 0x1cb9ad4c, Data2: 0xdbfa, Data3: 0x4c32, Data4: [8]byte{0xb1, 0x78, 0xc2, 0xf5, 0x68, 0xa7, 0x03, 0xb2}}
var recAudioCaptureIID = windows.GUID{Data1: 0xc8adbd64, Data2: 0xe71e, Data3: 0x48a0, Data4: [8]byte{0xa4, 0xde, 0x18, 0x5c, 0x39, 0x5c, 0xd3, 0x17}}

type recordAudioTrack struct {
	client, capture uintptr
	name            string
	pending         []byte
	running         bool
}

func openRecordAudio(mic bool) (*recordAudioTrack, error) {
	name := "System sound"
	flow := uintptr(0)
	flags := uintptr(0x00020000 | 0x80000000 | 0x08000000)
	if mic {
		name = "Microphone"
		flow = 1
		flags = 0x80000000 | 0x08000000
	}
	t := &recordAudioTrack{name: name}
	fail := func(label string, hr uintptr) (*recordAudioTrack, error) {
		t.close()
		return nil, fmt.Errorf("%s unavailable: %s (0x%08x)", name, label, uint32(hr))
	}
	var enumerator, device uintptr
	hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, 23, uintptr(unsafe.Pointer(&iidMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enumerator)))
	if failed(hr) || enumerator == 0 {
		return fail("audio device enumerator", hr)
	}
	defer com(enumerator, 2)
	hr = com(enumerator, 4, flow, 0, uintptr(unsafe.Pointer(&device)))
	if failed(hr) || device == 0 {
		return fail("default endpoint", hr)
	}
	defer com(device, 2)
	hr = com(device, 3, uintptr(unsafe.Pointer(&recAudioClientIID)), 23, 0, uintptr(unsafe.Pointer(&t.client)))
	if failed(hr) || t.client == 0 {
		return fail("audio client", hr)
	}
	// WAVEFORMATEX: PCM 48kHz stereo, 16bit. Exactly 18 packed bytes.
	var wav [18]byte
	binary.LittleEndian.PutUint16(wav[0:2], 1)
	binary.LittleEndian.PutUint16(wav[2:4], 2)
	binary.LittleEndian.PutUint32(wav[4:8], model.RecordAudioHz)
	binary.LittleEndian.PutUint32(wav[8:12], model.RecordAudioHz*4)
	binary.LittleEndian.PutUint16(wav[12:14], 4)
	binary.LittleEndian.PutUint16(wav[14:16], 16)
	hr = com(t.client, 3, 0, flags, 10_000_000, 0, uintptr(unsafe.Pointer(&wav[0])), 0)
	if failed(hr) {
		return fail("shared PCM stream", hr)
	}
	hr = com(t.client, 14, uintptr(unsafe.Pointer(&recAudioCaptureIID)), uintptr(unsafe.Pointer(&t.capture)))
	if failed(hr) || t.capture == 0 {
		return fail("capture service", hr)
	}
	return t, nil
}
func (t *recordAudioTrack) start() error {
	t.pending = nil
	if t.running {
		return nil
	}
	if hr := com(t.client, 10); failed(hr) {
		return fmt.Errorf("%s start failed (0x%08x)", t.name, uint32(hr))
	}
	t.running = true
	return nil
}
func (t *recordAudioTrack) pause() error {
	if t.running {
		hr := com(t.client, 11)
		t.running = false
		if failed(hr) {
			return fmt.Errorf("%s stop failed (0x%08x)", t.name, uint32(hr))
		}
		if hr = com(t.client, 12); failed(hr) {
			return fmt.Errorf("%s reset failed (0x%08x)", t.name, uint32(hr))
		}
	}
	t.pending = nil
	return nil
}
func (t *recordAudioTrack) close() {
	if t.client != 0 && t.running {
		com(t.client, 11)
		t.running = false
	}
	if t.capture != 0 {
		com(t.capture, 2)
		t.capture = 0
	}
	if t.client != 0 {
		com(t.client, 2)
		t.client = 0
	}
	t.pending = nil
}
func (t *recordAudioTrack) read() error {
	if !t.running {
		return nil
	}
	for packet := 0; packet < 128; packet++ {
		var next uint32
		if hr := com(t.capture, 5, uintptr(unsafe.Pointer(&next))); failed(hr) {
			return fmt.Errorf("%s device was lost (0x%08x)", t.name, uint32(hr))
		}
		if next == 0 {
			return nil
		}
		if next > model.RecordAudioHz {
			return errors.New("Audio packet exceeded recording limit")
		}
		var data uintptr
		var frames, flags uint32
		hr := com(t.capture, 3, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0)
		if failed(hr) {
			return fmt.Errorf("%s capture failed (0x%08x)", t.name, uint32(hr))
		}
		if frames > model.RecordAudioHz {
			com(t.capture, 4, uintptr(frames))
			return errors.New("Audio capture frame count exceeded limit")
		}
		n := int(frames) * 4
		if flags&2 != 0 || data == 0 {
			t.pending = append(t.pending, make([]byte, n)...)
		} else {
			t.pending = append(t.pending, unsafe.Slice((*byte)(unsafe.Pointer(data)), n)...)
		}
		if hr = com(t.capture, 4, uintptr(frames)); failed(hr) {
			return fmt.Errorf("%s audio release failed", t.name)
		}
		// A screen recorder must not accumulate private audio indefinitely.
		if len(t.pending) > model.RecordAudioHz*4 {
			copy(t.pending, t.pending[len(t.pending)-model.RecordAudioHz*4:])
			t.pending = t.pending[:model.RecordAudioHz*4]
		}
	}
	return errors.New("Audio capture packet backlog exceeded limit")
}
func (t *recordAudioTrack) consume(frames int) []byte {
	n := min(frames*4, len(t.pending)) &^ 3
	v := append([]byte(nil), t.pending[:n]...)
	copy(t.pending, t.pending[n:])
	t.pending = t.pending[:len(t.pending)-n]
	return v
}
