//go:build windows

package native

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

const stageMarker = "WinGo-Staging-Session.json"
const stageIncoming = "Staging-Incoming"

type stagingSession struct {
	Protocol     int    `json:"protocol"`
	TrayCompat   bool   `json:"tray_compat,omitempty"`
	Parent       uint32 `json:"parent"`
	Started      uint64 `json:"started"`
	Root         string `json:"root"`
	Dir          string `json:"dir"`
	BaseExe      string `json:"base_exe"`
	Stop         string `json:"stop"`
	ShellPID     uint32 `json:"shell_pid"`
	ShellStarted uint64 `json:"shell_started"`
}
type stagingSupervisor struct {
	Session    stagingSession
	Generation uint32
	GenName    string
	GenStop    windows.Handle
}

func stageRead(path string, v any) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 8193))
	if e != nil {
		return e
	}
	if len(b) > 8192 {
		return errors.New("staging record too large")
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if e = dec.Decode(v); e != nil {
		return e
	}
	if dec.Decode(new(any)) != io.EOF {
		return errors.New("trailing staging data")
	}
	return nil
}
func stageWrite(path string, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".pending-")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	if x := f.Close(); e == nil {
		e = x
	}
	if e != nil {
		return e
	}
	return os.Rename(tmp, path)
}
func stageSamePath(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }
func stageFileHash(path string) (string, error) {
	info, e := os.Lstat(path)
	if e != nil {
		return "", e
	}
	if !info.Mode().IsRegular() || info.Size() < 1024 || info.Size() > 64<<20 {
		return "", errors.New("candidate is not a bounded regular executable")
	}
	actual, e := filepath.EvalSymlinks(path)
	if e != nil || !stageSamePath(actual, path) {
		return "", errors.New("candidate reparse path refused")
	}
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, 64<<20+1))
	if e != nil || n != info.Size() {
		return "", errors.New("candidate changed while hashing")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func (s stagingSession) valid(dir string) bool {
	if s.Protocol != model.StagingProtocol || s.Parent == 0 || s.Started == 0 || s.ShellPID == 0 || s.ShellStarted == 0 || !validOverlayEvent(s.Stop) || !filepath.IsAbs(s.Root) || !filepath.IsAbs(s.Dir) || !stageSamePath(s.Dir, dir) || !stageSamePath(filepath.Dir(s.Dir), s.Root) || !strings.HasPrefix(filepath.Base(s.Dir), ".wingo-stage-") || !stageSamePath(filepath.Dir(s.BaseExe), s.Root) {
		return false
	}
	actual, e := filepath.EvalSymlinks(s.Dir)
	if e != nil || !stageSamePath(actual, s.Dir) {
		return false
	}
	identity := processWindowIdentity(s.Parent)
	return identity.Started == s.Started && stageSamePath(identity.Path, s.BaseExe) && sameSession(s.Parent)
}
func (s stagingSession) candidate(hash string) (string, error) {
	n, e := model.StagingExeName(hash)
	if e != nil {
		return "", e
	}
	path := filepath.Join(s.Root, n)
	got, e := stageFileHash(path)
	if e != nil || got != hash {
		return "", errors.New("staged executable checksum mismatch")
	}
	return path, nil
}
func newStagingSupervisor(exe, stop string, pid uint32, started uint64, shellPID uint32, shellStarted uint64, trayOpt ...bool) (*stagingSupervisor, error) {
	root := filepath.Dir(exe)
	dir, e := os.MkdirTemp(root, ".wingo-stage-")
	if e != nil {
		return nil, e
	}
	s := stagingSession{Protocol: model.StagingProtocol, TrayCompat: len(trayOpt) == 1 && trayOpt[0], Parent: pid, Started: started, Root: root, Dir: dir, BaseExe: exe, Stop: stop, ShellPID: shellPID, ShellStarted: shellStarted}
	g := &stagingSupervisor{Session: s, Generation: 1}
	if e = g.nextStop(); e != nil {
		os.RemoveAll(dir)
		return nil, e
	}
	if e = stageWrite(filepath.Join(dir, "session.json"), s); e != nil {
		g.close()
		return nil, e
	}
	if e = stageWrite(filepath.Join(root, stageMarker), s); e != nil {
		g.close()
		return nil, e
	}
	return g, nil
}
func (g *stagingSupervisor) nextStop() error {
	n, h, e := newOverlayEvent()
	if e != nil {
		return e
	}
	if g.GenStop != 0 {
		windows.CloseHandle(g.GenStop)
	}
	g.GenName, g.GenStop = n, h
	return nil
}
func (g *stagingSupervisor) close() {
	if g == nil {
		return
	}
	if g.GenStop != 0 {
		windows.CloseHandle(g.GenStop)
	}
	var live stagingSession
	if stageRead(filepath.Join(g.Session.Root, stageMarker), &live) == nil && stageSamePath(live.Dir, g.Session.Dir) {
		_ = os.Remove(filepath.Join(g.Session.Root, stageMarker))
	}
	_ = os.RemoveAll(g.Session.Dir)
}
func readStagingSession(dir string) (stagingSession, error) {
	var s stagingSession
	if e := stageRead(filepath.Join(dir, "session.json"), &s); e != nil || !s.valid(dir) {
		return s, errors.New("staging session identity unavailable")
	}
	return s, nil
}
func stageProbe(path string, trayOpt ...bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	out, e := exec.CommandContext(ctx, path, "-staging-probe").Output()
	if e != nil || strings.TrimSpace(string(out)) != fmt.Sprintf("WINGO_STAGING_PROTOCOL=%d", model.StagingProtocol) {
		return errors.New("candidate does not support this staging supervisor protocol")
	}
	if len(trayOpt) == 1 && trayOpt[0] {
		ctx2, cancel2 := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel2()
		out, e := exec.CommandContext(ctx2, path, "-staging-tray-probe").Output()
		if e != nil || strings.TrimSpace(string(out)) != "WINGO_STAGING_TRAY_PROTOCOL=1" {
			return errors.New("Candidate does not support the pinned experimental tray host")
		}
	}
	return nil
}

// Explicit operator action. Copy the downloaded hotfix into Staging-Incoming;
// never replace the live supervisor executable or launch arbitrary downloads.
func ApplyStagingUpdate(restartOnly ...bool) error {
	if windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("Run staging updates as your normal Windows user, not administrator")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	root := filepath.Dir(exe)
	var s stagingSession
	if e = stageRead(filepath.Join(root, stageMarker), &s); e != nil || !s.valid(s.Dir) || !stageSamePath(s.Root, root) || !stageSamePath(s.BaseExe, exe) {
		return errors.New("No active staging session. Start the guarded staging launcher first")
	}
	var status model.StagingMessage
	if e = stageRead(filepath.Join(s.Dir, "status.json"), &status); e != nil || status.Phase != "active" || status.Generation == 0 {
		return errors.New("Staging is not ready for another update")
	}
	restart := len(restartOnly) == 1 && restartOnly[0]
	var source, hash string
	if restart {
		hash = status.SHA256
		if status.Generation == 1 {
			source = s.BaseExe
		} else {
			source, e = s.candidate(hash)
			if e != nil {
				return e
			}
		}
	} else {
		incoming := filepath.Join(root, stageIncoming)
		mf, e := os.Open(filepath.Join(incoming, "SHA256SUMS.txt"))
		if e != nil {
			return errors.New("Extract the hotfix into Staging-Incoming first")
		}
		manifest, e := io.ReadAll(io.LimitReader(mf, (2<<20)+1))
		mf.Close()
		if e != nil || len(manifest) > 2<<20 {
			return errors.New("Extract the hotfix into Staging-Incoming first")
		}
		fields := strings.Fields(strings.SplitN(string(manifest), "\n", 2)[0])
		if len(fields) != 2 || fields[1] != "WinGo.exe" {
			return errors.New("Expected WinGo.exe checksum on first manifest line")
		}
		hash = fields[0]
		source = filepath.Join(incoming, "WinGo.exe")
		if status.SHA256 == hash {
			return errors.New("This build is already active; use Restart Staging Shell for an intentional same-build test")
		}
	}
	n, e := model.StagingExeName(hash)
	if e != nil {
		return e
	}
	got, e := stageFileHash(source)
	if e != nil || got != hash {
		return errors.New("Incoming executable did not match the selected checksum")
	}
	path := filepath.Join(root, n)
	if _, e = os.Stat(path); errors.Is(e, os.ErrNotExist) {
		f, e := os.Open(source)
		if e != nil {
			return e
		}
		dst, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			f.Close()
			return e
		}
		_, err := io.Copy(dst, io.LimitReader(f, 64<<20+1))
		f.Close()
		if x := dst.Close(); err == nil {
			err = x
		}
		if err != nil {
			_ = os.Remove(path)
			return err
		}
	} else if e != nil {
		return e
	}
	if _, e = s.candidate(hash); e != nil {
		return e
	}
	if e = stageProbe(path, s.TrayCompat); e != nil {
		return e
	}
	req := filepath.Join(s.Dir, "request.json")
	if _, e = os.Stat(req); e == nil {
		return errors.New("A staging update is already pending")
	}
	return stageWrite(req, model.StagingMessage{Generation: status.Generation + 1, Phase: "request", SHA256: hash})
}
func (g *stagingSupervisor) request() (model.StagingMessage, bool, error) {
	var m model.StagingMessage
	path := filepath.Join(g.Session.Dir, "request.json")
	e := stageRead(path, &m)
	if errors.Is(e, os.ErrNotExist) {
		return m, false, nil
	}
	_ = os.Remove(path)
	if e != nil {
		return m, false, e
	}
	if e = m.Validate(g.Generation+1, "request"); e != nil {
		return m, false, e
	}
	return m, true, nil
}
func (g *stagingSupervisor) writePhase(m model.StagingMessage) error {
	return stageWrite(filepath.Join(g.Session.Dir, "handoff.json"), m)
}
func (g *stagingSupervisor) ack(gen uint32, hash, phase string) bool {
	var m model.StagingMessage
	return stageRead(filepath.Join(g.Session.Dir, "ack.json"), &m) == nil && m.Generation == gen && m.SHA256 == hash && m.Phase == phase
}
func (g *stagingSupervisor) active(hash string) error {
	return stageWrite(filepath.Join(g.Session.Dir, "status.json"), model.StagingMessage{Generation: g.Generation, Phase: "active", SHA256: hash})
}

// Called by the independent watcher only after the original generation is
// gone and the complete successor list is published by the supervisor.
func stageOpenNext(stage stagingSession, handoff *model.StagingHandoff, current uint32, message model.StagingMessage, old []windows.Handle) ([]windows.Handle, error) {
	candidate, e := stage.candidate(message.SHA256)
	if e != nil || message.Validate(current+1, "launched") != nil || message.SHA256 != handoff.Hash {
		return nil, errors.New("staging executable or surface set changed")
	}
	refs, e := model.ParseShellSurfaces(message.Surfaces)
	if e != nil || len(refs) != 2 {
		return nil, errors.New("staging expected exactly two new surfaces")
	}
	var next []windows.Handle
	for _, r := range refs {
		if r.PID == stage.ShellPID {
			break
		}
		h, e := openShellSurfacePath(r, stage.Parent, stage.Started, candidate)
		if e != nil {
			break
		}
		next = append(next, h)
	}
	if e = handoff.Commit(time.Now(), message, waitShellSurfacesGone(old, 0) == nil, allShellSurfacesAlive(next)); e != nil {
		for _, h := range next {
			windows.CloseHandle(h)
		}
		return nil, e
	}
	return next, nil
}
