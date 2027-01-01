package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"math"
	"path/filepath"
	"strings"
)

type PlayerRects struct{ Toolbar, Notice, Video, Queue, Controls model.Rect }

// Shared by the renderer and actual MFPlay child HWND.
func PlayerLayout(w, h float64, queueOpen bool, notice ...bool) PlayerRects {
	pad := 10.
	toolbar := model.Rect{X: pad, Y: pad, W: max(1, w-2*pad), H: 46}
	controls := model.Rect{X: pad, Y: max(toolbar.Bottom()+4, h-104), W: max(1, w-2*pad), H: min(94., max(1., h-toolbar.Bottom()-14))}
	content := model.Rect{X: pad, Y: toolbar.Bottom() + 5, W: max(1, w-2*pad), H: max(1, controls.Y-toolbar.Bottom()-10)}
	r := PlayerRects{Toolbar: toolbar, Video: content, Controls: controls}
	if len(notice) > 0 && notice[0] && content.H > 55 {
		r.Notice = model.Rect{X: content.X, Y: content.Y, W: content.W, H: 30}
		content.Y += 35
		content.H -= 35
		r.Video = content
	}
	if queueOpen {
		if w >= 760 {
			qw := min(280., content.W*.30)
			r.Queue = model.Rect{X: content.Right() - qw, Y: content.Y, W: qw, H: content.H}
			r.Video.W -= qw + 8
		} else {
			r.Queue = content
			r.Video = model.Rect{}
		}
	}
	return r
}
func playerPalette(dark bool) Palette { return photoPalette(dark) }

// Reserve only the width occupied by the illustration, real title and CTA.
func playerEmptyGroup(video model.Rect, titleWidth float64) (size, groupWidth, x float64) {
	size = min(100., max(42., video.W*.19))
	groupWidth = min(video.W-32, size+18+max(128., titleWidth))
	x = video.X + (video.W-groupWidth)/2
	return
}
func playerClock(ticks int64) string {
	if ticks < 0 {
		return "—"
	}
	sec := ticks / model.PlayerSecond
	if sec >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", sec/3600, (sec/60)%60, sec%60)
	}
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}
func (c *canvas) player() {
	old := c.p
	c.p = utilityPalette(playerPalette(c.s.Dark), c.s)
	defer func() { c.p = old }()
	r := c.windowRect()
	c.appFrame(r, 24, c.p.Chrome)
	c.hit(r, "noop", "Player")
	c.previewTitleHit(r)
	p := &c.s.Player
	l := PlayerLayout(r.W, r.H, p.QueueOpen, p.Notice != "")
	offset := func(q model.Rect) model.Rect { q.X += r.X; q.Y += r.Y; return q }
	tb, video, queue, ctrl := offset(l.Toolbar), offset(l.Video), offset(l.Queue), offset(l.Controls)
	right := tb.Right() - 3
	c.button(model.Rect{X: right - 38, Y: tb.Y + 5, W: 38, H: 36}, "player:theme", "", map[bool]string{true: "sun", false: "moon"}[c.s.Dark], "")
	right -= 43
	if p.Current() != "" {
		fill := ""
		if p.QueueOpen {
			fill = c.p.Soft
		}
		c.button(model.Rect{X: right - 38, Y: tb.Y + 5, W: 38, H: 36}, "player:queue", "", "list", fill)
		right -= 42
		c.button(model.Rect{X: right - 38, Y: tb.Y + 5, W: 38, H: 36}, "player:fullscreen", "", map[bool]string{true: "minimize", false: "maximize"}[p.Fullscreen], "")
		openW := min(130., max(40., tb.W-168))
		c.bloomAction(model.Rect{X: tb.X + 3, Y: tb.Y + 5, W: openW, H: 36}, "player:open", map[bool]string{true: "", false: "Open files"}[openW < 96], "folder-open", c.p.Soft, c.p.Ink)
	}
	if video.W > 1 {
		fill := c.p.Paper
		if p.Snapshot.VideoKnown {
			fill = "#131316"
		}
		c.rr(video.X, video.Y, video.W, video.H, 22, fill)
		if p.Loading {
			c.opticalCentered("Opening media", video.X+video.W/2, video.Y+video.H/2, 18, 600, c.p.Sub)
		} else if p.Error != "" {
			c.icon("triangle-alert", video.X+video.W/2-20, video.Y+video.H/2-45, 40, c.p.Sub)
			c.opticalCentered(c.ellipsis(p.Error, video.W-34, 14, 500), video.X+video.W/2, video.Y+video.H/2+18, 14, 500, c.p.Ink)
			c.bloomAction(model.Rect{X: video.X + video.W/2 - 58, Y: video.Y + video.H/2 + 44, W: 116, H: 37}, "player:open", "Open files", "folder-open", c.p.Active, utilityOn(c.p.Paper, c.s, c.p.Active))
		} else if p.Current() == "" {
			size, groupW, xx := playerEmptyGroup(video, c.measure("Play local media", 19, 630))
			cy := video.Y + video.H/2
			c.rr(xx, cy-size/2, size, size, size*.32, c.p.Soft)
			c.icon("play", xx+size*.32, cy-size*.18, size*.36, c.p.Primary)
			tx := xx + size + 18
			tw := max(30., groupW-size-18)
			c.opticalText(c.ellipsis("Play local media", tw, 19, 630), tx, cy-16, 19, 630, c.p.Ink)
			c.bloomAction(model.Rect{X: tx, Y: cy + 8, W: min(128., tw), H: 36}, "player:open", "Open files", "folder-open", c.p.Active, utilityOn(c.p.Paper, c.s, c.p.Active))
		} else if !p.Snapshot.VideoKnown {
			size := min(100., max(44., video.W*.22))
			cx, cy := video.X+video.W/2, video.Y+video.H/2
			c.rr(cx-size/2, cy-size*.88, size, size, 26, c.p.Soft)
			c.icon("music-2", cx-size*.18, cy-size*.70, size*.36, c.p.Primary)
			name := strings.TrimSuffix(filepath.Base(p.Current()), filepath.Ext(p.Current()))
			c.opticalCentered(c.ellipsis(name, video.W-34, 22, 620), cx, cy+size*.42, 22, 620, c.p.Ink)
		} else if !c.s.NativeMode {
			c.opticalCentered("Native video surface", video.X+video.W/2, video.Y+video.H/2, 18, 500, "#d7d7df")
		}
	}
	if queue.W > 1 {
		c.rr(queue.X, queue.Y, queue.W, queue.H, 20, c.p.Paper)
		c.opticalText("Queue", queue.X+13, queue.Y+24, 15, 630, c.p.Ink)
		c.rightText(fmt.Sprint(len(p.Queue)), queue.Right()-13, c.opticalBaseline(queue.Y+24, 12, 400), 12, 400, c.p.Sub)
		rowY := queue.Y + 43
		visible := max(1, int((queue.Bottom()-rowY-8)/42))
		limit := max(0, len(p.Queue)-visible)
		start := min(p.QueueScroll, limit)
		c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: queue.X, Y: rowY, W: queue.W, H: max(1, queue.Bottom()-rowY)}, Path: "@player-queue", Limit: limit})
		for i := start; i < len(p.Queue) && rowY+40 <= queue.Bottom(); i++ {
			q := model.Rect{X: queue.X + 7, Y: rowY, W: queue.W - 14, H: 40}
			act := fmt.Sprintf("player:select:%d", i)
			if i == p.Index {
				c.rr(q.X, q.Y, q.W, q.H, 14, c.p.Soft)
			}
			c.icon(map[bool]string{true: "play", false: "music-2"}[i == p.Index], q.X+10, q.Y+12, 16, c.p.Ink)
			c.opticalText(c.ellipsis(filepath.Base(p.Queue[i]), q.W-42, 13, 400), q.X+34, q.Y+20, 13, 400, c.p.Ink)
			c.hit(q, act, filepath.Base(p.Queue[i]))
			rowY += 42
		}
	}
	if l.Notice.W > 0 {
		n := offset(l.Notice)
		c.rr(n.X, n.Y, n.W, n.H, 12, c.p.Soft)
		c.opticalCentered(c.ellipsis(p.Notice, n.W-24, 12, 500), n.X+n.W/2, n.Y+n.H/2, 12, 500, c.p.Ink)
	}
	c.playerControls(ctrl)
}
func (c *canvas) playerControls(r model.Rect) {
	p := &c.s.Player
	c.rr(r.X, r.Y, r.W, r.H, 20, c.p.Paper)
	enabled := p.Current() != "" && !p.Loading && p.Error == ""
	value := 0
	seekOK := enabled && p.Snapshot.DurationKnown && p.Snapshot.PositionKnown && p.Snapshot.Duration > 0
	if seekOK {
		value = int(math.Round(100 * float64(p.Snapshot.Position) / float64(p.Snapshot.Duration)))
	}
	if seekOK {
		value = c.s.SliderDisplayedValue("player:seek:", value)
	}
	position, duration := "—", "—"
	if p.Snapshot.PositionKnown {
		position = playerClock(p.Snapshot.Position)
	}
	if p.Snapshot.DurationKnown {
		duration = playerClock(p.Snapshot.Duration)
	}
	if seekOK && c.s.SliderPreview.Active && c.s.SliderPreview.Prefix == "player:seek:" {
		position = playerClock(int64(float64(p.Snapshot.Duration) * c.s.SliderPreview.Fraction))
	}
	timeW := max(42., c.measure(duration, 12, 400)+8)
	if !p.Snapshot.DurationKnown {
		timeW = max(timeW, c.measure(position, 12, 400)+8)
	}
	seek := model.Rect{X: r.X + 14 + timeW, Y: r.Y + 13, W: max(20, r.W-28-2*timeW), H: 10}
	c.opticalText(position, r.X+11, r.Y+18, 12, 400, c.p.Sub)
	c.rightText(duration, r.Right()-11, c.opticalBaseline(r.Y+18, 12, 400), 12, 400, c.p.Sub)
	c.playerSlider(seek, "player:seek:", value, seekOK)
	cy := r.Y + 57
	cx := r.X + r.W/2
	play := model.Rect{X: cx - 24, Y: cy - 24, W: 48, H: 48}
	playIcon := "play"
	if p.Snapshot.Known && p.Snapshot.State == model.PlayerPlaying {
		playIcon = "pause"
	}
	if enabled {
		c.bloomAction(play, "player:toggle", "", playIcon, c.p.Active, utilityOn(c.p.Paper, c.s, c.p.Active))
		c.button(model.Rect{X: cx - 66, Y: cy - 18, W: 36, H: 36}, "player:previous", "", "skip-back", "")
		c.button(model.Rect{X: cx + 30, Y: cy - 18, W: 36, H: 36}, "player:next", "", "skip-forward", "")
	} else {
		c.rr(play.X, play.Y, play.W, play.H, 24, c.p.Soft)
		c.icon("play", cx-9, cy-9, 18, c.p.Sub)
	}
	if enabled && r.W >= 330 {
		repeatLabel := "Repeat off"
		if p.Repeat == model.PlayerRepeatTrack {
			repeatLabel = "Repeat one"
		} else if p.Repeat == model.PlayerRepeatList {
			repeatLabel = "Repeat all"
		}
		q := model.Rect{X: r.X + 12, Y: cy - 18, W: min(104., r.W*.24), H: 36}
		fill := c.p.Soft
		if p.Repeat != model.PlayerRepeatOff {
			fill = blendColor(c.p.Soft, c.p.Active, .25)
		}
		c.bloomAction(q, "player:repeat", repeatLabel, "", fill, c.p.Ink)
		if p.Snapshot.MutedKnown {
			c.button(model.Rect{X: r.Right() - 44, Y: cy - 18, W: 36, H: 36}, "player:mute", "", "volume-2", map[bool]string{true: c.p.Soft, false: ""}[p.Snapshot.Muted])
			if p.Snapshot.Muted {
				c.line(r.Right()-35, cy+8, r.Right()-17, cy-8, c.p.Ink)
			}
		}
		if r.W >= 560 && p.Snapshot.VolumeKnown {
			vol := c.s.SliderDisplayedValue("player:volume:", int(math.Round(p.Snapshot.Volume*100)))
			c.playerSlider(model.Rect{X: r.Right() - 160, Y: cy - 4, W: 105, H: 8}, "player:volume:", vol, true)
		}
	}
}
func (c *canvas) playerSlider(r model.Rect, prefix string, value int, enabled bool) {
	c.rr(r.X, r.Y, r.W, r.H, r.H/2, c.p.Soft)
	if !enabled {
		return
	}
	f := c.s.SliderFraction(prefix, value)
	if f > 0 {
		c.rr(r.X, r.Y, r.W*f, r.H, r.H/2, c.p.Active)
	}
	c.rr(r.X+r.W*f-3, r.Y-4, 6, r.H+8, 3, c.p.Active)
	for i := 0; i <= 100; i++ {
		q := model.Rect{X: r.X + float64(i)*r.W/101, Y: r.Y - 6, W: r.W/101 + .15, H: r.H + 12}
		c.hit(q, fmt.Sprintf("%s%d", prefix, i), "Slider")
	}
}
