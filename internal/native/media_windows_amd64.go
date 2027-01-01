//go:build windows && amd64

package native

import (
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// GlobalSystemMediaTransportControlsSessionManager statics per Microsoft
// WinRT metadata. We only query the current session and never start a player
// or control a different session when the OS changes selection.
var iidMediaManagerStatics = windows.GUID{Data1: 0x2050c4ee, Data2: 0x11a0, Data3: 0x57de, Data4: [8]byte{0xae, 0xd7, 0xc9, 0x7c, 0x70, 0x33, 0x82, 0x45}}

func mediaBool(obj uintptr, slot int) bool {
	var v uint8
	return !failed(com(obj, slot, uintptr(unsafe.Pointer(&v)))) && v != 0
}
func mediaRead(session uintptr, metadata bool) model.MediaSession {
	if session == 0 {
		return model.MediaSession{}
	}
	m := model.MediaSession{Source: winrtString(session, 6), Active: true}
	var play uintptr
	if !failed(com(session, 9, uintptr(unsafe.Pointer(&play)))) && play != 0 {
		defer com(play, 2)
		var state int32
		if !failed(com(play, 7, uintptr(unsafe.Pointer(&state)))) {
			m.Playing = state == 4
			m.Active = state != 0
		}
		var controls uintptr
		if !failed(com(play, 6, uintptr(unsafe.Pointer(&controls)))) && controls != 0 {
			defer com(controls, 2)
			m.CanPlay = mediaBool(controls, 6)
			m.CanPause = mediaBool(controls, 7)
			m.CanNext = mediaBool(controls, 12)
			m.CanPrevious = mediaBool(controls, 13)
			m.CanToggle = mediaBool(controls, 16)
			m.CanSeek = mediaBool(controls, 20)
		}
		// Optional WinRT IReference<Double> playback rate, getter slot 6.
		var rate uintptr
		if !failed(com(play, 10, uintptr(unsafe.Pointer(&rate)))) && rate != 0 {
			var value float64
			if !failed(com(rate, 6, uintptr(unsafe.Pointer(&value)))) {
				m.Timeline.Rate = value
			}
			com(rate, 2)
		}
	}
	if m.Active {
		var timeline uintptr
		if !failed(com(session, 8, uintptr(unsafe.Pointer(&timeline)))) && timeline != 0 {
			t := &m.Timeline
			fields := []*int64{&t.Start, &t.End, &t.MinSeek, &t.MaxSeek, &t.Position}
			valid := true
			for i, v := range fields {
				if failed(com(timeline, 6+i, uintptr(unsafe.Pointer(v)))) {
					if i == 2 || i == 3 {
						m.CanSeek = false
						*v = 0
					} else {
						valid = false
					}
				}
			}
			var updated int64
			if !failed(com(timeline, 11, uintptr(unsafe.Pointer(&updated)))) && updated > 116444736000000000 {
				sec := (updated - 116444736000000000) / 10_000_000
				rem := (updated - 116444736000000000) % 10_000_000
				t.Updated = time.Unix(sec, rem*100)
			}
			com(timeline, 2)
			if !valid || !t.Valid() {
				m.Timeline = model.MediaTimeline{}
			}
		}
		m.CanSeek = m.CanSeek && m.Timeline.Seekable()
	}
	if metadata && m.Active {
		var op, props uintptr
		if !failed(com(session, 7, uintptr(unsafe.Pointer(&op)))) && winrtAwait(op, unsafe.Pointer(&props), 4*time.Second) == nil && props != 0 {
			defer com(props, 2)
			m.Title = winrtString(props, 6)
			m.Artist = winrtString(props, 9)
		}
	}
	return m
}
func readOrChangeMedia(action string, expected model.MediaSession) model.MediaSession {
	failure := model.MediaSession{Status: "Media integration unavailable"}
	done, err := winrtStart()
	if err != nil {
		return failure
	}
	defer done()
	factory, err := winrtFactory("Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager", &iidMediaManagerStatics)
	if err != nil {
		return failure
	}
	defer com(factory, 2)
	var op, manager uintptr
	if failed(com(factory, 6, uintptr(unsafe.Pointer(&op)))) || winrtAwait(op, unsafe.Pointer(&manager), 5*time.Second) != nil || manager == 0 {
		return failure
	}
	defer com(manager, 2)
	var session uintptr
	if failed(com(manager, 6, uintptr(unsafe.Pointer(&session)))) {
		return failure
	}
	if session == 0 {
		return model.MediaSession{}
	}
	defer com(session, 2)
	m := mediaRead(session, true)
	if action == "" {
		return m
	}
	if !m.MatchesCommand(expected, action) {
		m.Status = "Media session changed"
		return m
	}
	slot := 0
	switch action {
	case "play":
		slot = 10
		if !m.CanPlay {
			slot = 20
		}
	case "pause":
		slot = 11
		if !m.CanPause {
			slot = 20
		}
	case "next":
		slot = 16
	case "previous":
		slot = 17
	}
	op = 0
	var accepted uint8
	var result uintptr
	if target, ok := m.SeekTarget(action); ok {
		// Only the revalidated current session and bounded seek window.
		result = com(session, 24, uintptr(target), uintptr(unsafe.Pointer(&op)))
	} else if slot != 0 {
		result = com(session, slot, uintptr(unsafe.Pointer(&op)))
	} else {
		return m
	}
	if failed(result) || winrtAwait(op, unsafe.Pointer(&accepted), 3*time.Second) != nil || accepted == 0 {
		m.Status = "Player did not accept the command"
		return m
	}
	// Read the current session a second time, not the old session's cached
	// state, because a skip can move between media sessions.
	time.Sleep(180 * time.Millisecond)
	var current uintptr
	if failed(com(manager, 6, uintptr(unsafe.Pointer(&current)))) || current == 0 {
		return model.MediaSession{Status: "Media state not yet verified"}
	}
	defer com(current, 2)
	return mediaRead(current, true)
}
