//go:build windows

package native

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
)

type runCompletionRequest struct {
	input     string
	revision  uint64
	direction int
}
type runCompletionResult struct {
	request runCompletionRequest
	paths   []string
	limited bool
	status  string
}
type runCompletionName struct {
	name string
	dir  bool
}

// Bounded read-only enumeration of one explicitly typed local directory.
// No recursive scan, network path, link traversal, command launch or writes.
func collectRunCompletions(req runCompletionRequest) runCompletionResult {
	result := runCompletionResult{request: req}
	v := strings.TrimSpace(req.input)
	quoted := strings.HasPrefix(v, "\"")
	if quoted {
		v = strings.TrimPrefix(v, "\"")
		v = strings.TrimSuffix(v, "\"")
	}
	if strings.Contains(v, "\"") || len(v) > 4096 {
		result.status = "Enter a local path without arguments"
		return result
	}
	v = expandRunCommand(v)
	if len(v) > 4096 || !filepath.IsAbs(v) || strings.HasPrefix(v, `\\`) || strings.HasPrefix(v, "//") {
		result.status = "Enter a local folder path to complete"
		return result
	}
	dir, prefix := filepath.Dir(v), filepath.Base(v)
	if strings.HasSuffix(v, `\`) || strings.HasSuffix(v, "/") {
		dir, prefix = filepath.Clean(v), ""
	}
	fs, identity, e := openLocalIndexRoot(dir)
	if e != nil {
		result.status = "Folder unavailable"
		return result
	}
	defer fs.Close()
	f, e := fs.Open(".")
	if e != nil {
		result.status = "Folder unavailable"
		return result
	}
	defer f.Close()
	entries := make([]runCompletionName, 0, 128)
	prefix = strings.ToLower(prefix)
	for batch := 0; batch < 16; batch++ {
		rows, re := f.ReadDir(256)
		for _, entry := range rows {
			if !strings.HasPrefix(strings.ToLower(entry.Name()), prefix) {
				continue
			}
			info, e := fs.Lstat(entry.Name())
			if e != nil || !model.IndexItemAllowed(info) {
				continue
			}
			entries = append(entries, runCompletionName{entry.Name(), info.IsDir()})
		}
		if re != nil && !errors.Is(re, io.EOF) {
			result.status = "Folder unavailable"
			return result
		}
		if errors.Is(re, io.EOF) || len(rows) == 0 {
			break
		}
		if batch == 15 {
			result.limited = true
		}
	}
	// The original root was pinned during opening, but it could have been
	// renamed/replaced during a scan. Re-open through the same guarded path.
	current, actual, e := openLocalIndexRoot(dir)
	if e != nil {
		result.status = "Folder changed; try again"
		return result
	}
	current.Close()
	if !os.SameFile(identity, actual) {
		result.status = "Folder changed; try again"
		return result
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := strings.ToLower(entries[i].name), strings.ToLower(entries[j].name)
		if a == b {
			return entries[i].name < entries[j].name
		}
		return a < b
	})
	if len(entries) > 128 {
		entries = entries[:128]
		result.limited = true
	}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.name)
		if entry.dir {
			path += `\`
		}
		if quoted || strings.Contains(path, " ") {
			path = "\"" + path + "\""
		}
		if len(path) <= 4096 {
			result.paths = append(result.paths, path)
		}
	}
	if len(result.paths) == 0 {
		result.status = "No matching local paths"
		if result.limited {
			result.status = "Folder completion limit reached; type more characters"
		}
	}
	return result
}
func (h *host) resetRunCompletion() {
	h.state.RunRevision++
	if h.state.RunStatus == "Finding local paths…" {
		h.state.RunStatus = ""
	}
	h.runCycle = model.RunPathCycle{}
	h.runCompletionPending = nil
	h.runCompletionLimited = false
}
func (h *host) runComplete(direction int) {
	s := h.state
	if path, ok := h.runCycle.Step(s.RunInput, s.RunRevision, direction); ok {
		s.RunInput = path
		s.SetFocus("run")
		s.RunStatus = ""
		if h.runCompletionLimited {
			s.RunStatus = "More matches may exist; type to narrow"
		}
		return
	}
	h.runCycle = model.RunPathCycle{}
	req := runCompletionRequest{s.RunInput, s.RunRevision, direction}
	// At most one local path worker. Repeated Tab while a matching request
	// is pending updates direction without launching a second scan.
	h.runCompletionPending = &req
	s.RunStatus = "Finding local paths…"
	h.startRunCompletion()
}
func (h *host) startRunCompletion() {
	if h.runCompletionBusy || h.runCompletionPending == nil || h.hwnd == 0 {
		return
	}
	req := *h.runCompletionPending
	h.runCompletionBusy = true
	if h.runCompletionResults == nil {
		h.runCompletionResults = make(chan runCompletionResult, 1)
	}
	ch, hwnd := h.runCompletionResults, h.hwnd
	go func() { ch <- collectRunCompletions(req); pPostMessage.Call(hwnd, 0x8071, 0, 0) }()
}
func (h *host) finishRunCompletion() {
	select {
	case result := <-h.runCompletionResults:
		h.runCompletionBusy = false
		s := h.state
		if h.runCompletionPending != nil {
			req := *h.runCompletionPending
			live := s.Panel == "Run" && s.Focus == "run" && s.RunInput == req.input && s.RunRevision == req.revision
			if !live {
				h.runCompletionPending = nil
				if s.Panel == "Run" && s.RunStatus == "Finding local paths…" {
					s.RunStatus = ""
				}
				return
			}
			if req.input == result.request.input && req.revision == result.request.revision {
				h.runCompletionPending = nil
				h.runCycle = model.NewRunPathCycle(req.input, req.revision, result.paths)
				h.runCompletionLimited = result.limited
				s.RunStatus = result.status
				if path, ok := h.runCycle.Step(req.input, req.revision, req.direction); ok {
					s.RunInput = path
					s.SetFocus("run")
					if result.limited {
						s.RunStatus = "More matches may exist; type to narrow"
					}
				}
				return
			}
			h.startRunCompletion()
		}
	default:
	}
}
