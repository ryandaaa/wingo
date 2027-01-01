package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"testing"
)

func TestPlayerLayoutControlsAndNativeSurface(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Window = "Player"
	s.Surface = model.SurfaceWindow
	for _, d := range []struct {
		w, h  int
		scale float64
	}{{1160, 720, 1}, {1200, 800, 1.25}, {720, 520, 1.5}} {
		for _, open := range []bool{false, true} {
			s.Player = model.Player{Queue: []string{"/local/recording.wav", "/local/clip.mp4"}, QueueOpen: open, Snapshot: model.PlayerSnapshot{Known: true, State: model.PlayerPlaying, PositionKnown: true, DurationKnown: true, Duration: 210 * model.PlayerSecond, Position: 54 * model.PlayerSecond, MutedKnown: true, VolumeKnown: true, Volume: .7}}
			w, h := float64(d.w)/d.scale, float64(d.h)/d.scale
			l := PlayerLayout(w, h, open)
			for _, r := range []model.Rect{l.Toolbar, l.Video, l.Queue, l.Controls} {
				if r.W > 0 && (r.X < 0 || r.Y < 0 || r.Right() > w+.01 || r.Bottom() > h+.01) {
					t.Fatalf("outside player %v %v", d, r)
				}
			}
			if l.Video.H > 0 && l.Video.Bottom() > l.Controls.Y {
				t.Fatal("video overlaps controls")
			}
			if l.Video.W > 0 && l.Queue.W > 0 && l.Video.Right() > l.Queue.X {
				t.Fatal("video overlaps queue")
			}
			f := e.Render(s, d.w, d.h, d.scale)
			seen := map[string]bool{}
			for _, hit := range f.Hits {
				if strings.HasPrefix(hit.Action, "player:") {
					seen[hit.Action] = true
					if hit.Rect.X < 0 || hit.Rect.Y < 0 || hit.Rect.Right() > w+.5 || hit.Rect.Bottom() > h+.5 {
						t.Fatalf("outside hit %v %v", d, hit)
					}
				}
			}
			for _, act := range []string{"player:open", "player:toggle", "player:queue", "player:seek:100", "player:seek:0"} {
				if !seen[act] {
					t.Fatalf("missing %s at %v", act, d)
				}
			}
			if open && !seen["player:select:1"] {
				t.Fatal("queue action unavailable")
			}
		}
	}
	s.Player = model.Player{}
	f := e.Render(s, 720, 520, 1.5)
	for _, hit := range f.Hits {
		if strings.HasPrefix(hit.Action, "player:seek:") {
			t.Fatal("seek on empty player")
		}
	}
}

func TestPlayerEmptyGroupUsesVisibleWidth(t *testing.T) {
	for _, w := range []float64{460, 940, 1140} {
		video := model.Rect{X: 10, Y: 61, W: w, H: 320}
		title := 146.
		size, width, x := playerEmptyGroup(video, title)
		visible := size + 18 + title
		if width != visible || x+visible/2 != video.X+video.W/2 {
			t.Fatalf("empty state not optically centered: %f %f %f", w, width, x)
		}
	}
}
