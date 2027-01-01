//go:build windows && amd64

package native

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type pdfWorkerOutput struct {
	data [1]byte
	n    int
}

func (w *pdfWorkerOutput) Write(b []byte) (int, error) {
	if len(b)+w.n > 1 {
		return 0, errors.New("Unexpected PDF worker output")
	}
	if len(b) == 1 {
		w.data[0] = b[0]
		w.n++
	}
	return len(b), nil
}

// The child blocks on stdin until its job limits have been installed. If a
// policy prevents job assignment, terminate it instead of parsing unbounded.
func boundedPDFMatch(ctx context.Context, data []byte, phrase string) (bool, error) {
	if len(data) > model.ContentFileLimit || len(phrase) > 2048 {
		return false, errors.New("PDF search input too large")
	}
	ctx, cancel := context.WithTimeout(ctx, 1800*time.Millisecond)
	defer cancel()
	exe, e := os.Executable()
	if e != nil {
		return false, e
	}
	job, e := windows.CreateJobObject(nil, nil)
	if e != nil {
		return false, e
	}
	defer windows.CloseHandle(job)
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | windows.JOB_OBJECT_LIMIT_PROCESS_MEMORY | windows.JOB_OBJECT_LIMIT_ACTIVE_PROCESS
	info.BasicLimitInformation.ActiveProcessLimit = 1
	info.ProcessMemoryLimit = 128 << 20
	if _, e = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); e != nil {
		return false, e
	}
	cmd := exec.CommandContext(ctx, exe, "-content-pdf-worker")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "GOMEMLIMIT=64MiB", "GOMAXPROCS=1", "GOTRACEBACK=none")
	input, e := cmd.StdinPipe()
	if e != nil {
		return false, e
	}
	var output pdfWorkerOutput
	cmd.Stdout = &output
	cmd.Stderr = io.Discard
	if e = cmd.Start(); e != nil {
		input.Close()
		return false, e
	}
	done := false
	defer func() {
		if !done {
			input.Close()
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	proc, e := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(cmd.Process.Pid))
	if e != nil {
		return false, e
	}
	e = windows.AssignProcessToJobObject(job, proc)
	windows.CloseHandle(proc)
	if e != nil {
		return false, e
	}
	var header [8]byte
	binary.LittleEndian.PutUint32(header[:4], uint32(len(phrase)))
	binary.LittleEndian.PutUint32(header[4:], uint32(len(data)))
	payload := io.MultiReader(bytes.NewReader(header[:]), strings.NewReader(phrase), bytes.NewReader(data))
	_, e = io.Copy(input, payload)
	input.Close()
	if e != nil {
		return false, e
	}
	e = cmd.Wait()
	done = true
	if e != nil || output.n != 1 || output.data[0] == '!' {
		return false, errors.New("PDF unsupported or worker budget exceeded")
	}
	if output.data[0] == '1' {
		return true, nil
	}
	if output.data[0] == '0' {
		return false, nil
	}
	return false, errors.New("Invalid PDF result")
}
func nativeContentMatcher(ctx context.Context) func(string, []byte, string) (bool, error) {
	pdfCount := 0
	return func(name string, data []byte, phrase string) (bool, error) {
		if strings.EqualFold(filepath.Ext(name), ".pdf") {
			pdfCount++
			if pdfCount > 64 {
				return false, errors.New("PDF count limit")
			}
			return boundedPDFMatch(ctx, data, phrase)
		}
		return model.ContentMatches(name, data, phrase)
	}
}
