package model

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"time"
)

const RecordFPS = 30
const RecordAudioHz = 48000
const MaxRecordBytes int64 = 2 << 30
const MaxRecordTime = time.Hour

type RecordingState struct {
	Mode, SystemSound, Microphone            bool
	Active, Starting, Paused, Stopping, Done bool
	HUDExcluded                              bool
	Width, Height, Frames                    int
	ElapsedMS                                int64
	Path, Recovery, Error                    string
}
type RecordingOutcome struct {
	Path, Recovery, Error string
	Frames                int
	ElapsedMS             int64
}

func (s *RecordingState) ResetResult() {
	s.Done = false
	s.Path = ""
	s.Recovery = ""
	s.Error = ""
	s.Frames = 0
	s.ElapsedMS = 0
}

// Keep the selected region exact; never expand a tiny selection to unselected
// desktop pixels. The H.264 output is even-sized and scaled down to a useful
// software-encoder budget rather than claiming hardware acceleration.
func RecordingSize(w, h int) (int, int, bool) {
	if !ValidCaptureSize(w, h) || w < 160 || h < 160 {
		return 0, 0, false
	}
	k := min(1., min(1920./float64(w), 1080./float64(h)))
	x, y := int(math.Floor(float64(w)*k))&^1, int(math.Floor(float64(h)*k))&^1
	if x < 160 || y < 160 {
		return 0, 0, false
	}
	return x, y, true
}
func RecordingBitrate(w, h int) uint32 {
	return uint32(max(2_000_000, min(12_000_000, int64(w)*int64(h)*RecordFPS/10)))
}

// All times are elapsed 100ns units. A paused interval and a long sleep gap
// are not encoded. Timestamps never move backwards.
type RecordingClock struct{ Last, Active time.Duration }

func (c *RecordingClock) Advance(real time.Duration, skip bool) int64 {
	d := real - c.Last
	c.Last = real
	if !skip && d >= 0 && d < 3*time.Second {
		c.Active += d
	}
	return int64(c.Active / 100)
}
func RecordingTimeText(ms int64) string {
	s := max(int64(0), ms/1000)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, (s/60)%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}
func RecordingHUDPosition(selection, work image.Rectangle, w, h, gap int) image.Point {
	x := max(work.Min.X+gap, min(work.Max.X-w-gap, selection.Min.X+(selection.Dx()-w)/2))
	at := selection.Max.Y + gap
	if at+h > work.Max.Y-gap {
		at = selection.Min.Y - gap - h
	}
	if at < work.Min.Y+gap {
		at = work.Max.Y - gap - h
	}
	return image.Pt(x, max(work.Min.Y, at))
}

// PCM16 stereo. A short packet on one input does not block the other; only
// observed samples are mixed. Missing frames are silence and clipping saturates.
func MixRecordingPCM(tracks [][]byte, frames int) []byte {
	if frames < 0 || frames > RecordAudioHz {
		return nil
	}
	out := make([]byte, frames*4)
	for i := 0; i < len(out); i += 2 {
		sum := 0
		for _, track := range tracks {
			if i+2 <= len(track) {
				sum += int(int16(binary.LittleEndian.Uint16(track[i : i+2])))
			}
		}
		sum = max(-32768, min(32767, sum))
		binary.LittleEndian.PutUint16(out[i:i+2], uint16(int16(sum)))
	}
	return out
}

// Verify a finalized ISO BMFF container has an actual file type, media data
// and movie index. This is not a decoder or a claim of Windows playback.
func ValidateRecordingMP4(r io.ReaderAt, size int64) error {
	if size < 24 || size > MaxRecordBytes+64<<20 {
		return errors.New("Recording file size invalid")
	}
	seen := map[string]bool{}
	var pos int64
	for i := 0; pos < size && i < 100000; i++ {
		var h [16]byte
		if _, e := r.ReadAt(h[:8], pos); e != nil {
			return e
		}
		n := int64(binary.BigEndian.Uint32(h[:4]))
		header := int64(8)
		if n == 1 {
			if _, e := r.ReadAt(h[8:], pos+8); e != nil {
				return e
			}
			sz := binary.BigEndian.Uint64(h[8:])
			if sz > uint64(size-pos) {
				return errors.New("Invalid extended MP4 box")
			}
			n = int64(sz)
			header = 16
		}
		if n == 0 {
			n = size - pos
		}
		if n < header || n > size-pos {
			return errors.New("Invalid MP4 box length")
		}
		kind := string(h[4:8])
		if n > header {
			seen[kind] = true
		}
		pos += n
	}
	if pos != size || !seen["ftyp"] || !seen["mdat"] || !seen["moov"] {
		return errors.New("MP4 recording has not been finalized")
	}
	return nil
}
