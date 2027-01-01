//go:build windows

package native

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

type sevenZipProcess struct {
	cmd    *exec.Cmd
	output io.ReadCloser
	job    windows.Handle
	cancel context.CancelFunc
	waited bool
}

func (p *sevenZipProcess) close() {
	if !p.waited {
		_ = p.cmd.Process.Kill()
		_ = p.output.Close()
		_ = p.cmd.Wait()
		p.waited = true
	}
	_ = windows.CloseHandle(p.job)
	p.cancel()
}
func (p *sevenZipProcess) finish() error {
	var extra [1]byte
	n, e := p.output.Read(extra[:])
	if n != 0 || e != io.EOF {
		return errors.New("Unexpected 7z worker output")
	}
	e = p.cmd.Wait()
	p.waited = true
	if e != nil {
		return errors.New("7z extraction failed, archive corrupt or worker budget exceeded")
	}
	return nil
}

// The worker blocks on its first framed input. No archive parsing occurs
// until the child has been assigned to the memory/one-process/kill-on-close
// job. Refuse unsupported nesting rather than falling back to an unbounded
// decoder. The child cannot choose a destination or write extracted files.
func startSevenZip(ctx context.Context, p string, extract bool, selection []string) (*sevenZipProcess, error) {
	duration := 45 * time.Second
	if extract {
		duration = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, duration)
	exe, e := os.Executable()
	if e != nil {
		cancel()
		return nil, e
	}
	job, e := windows.CreateJobObject(nil, nil)
	if e != nil {
		cancel()
		return nil, e
	}
	fail := func(e error) (*sevenZipProcess, error) { windows.CloseHandle(job); cancel(); return nil, e }
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | windows.JOB_OBJECT_LIMIT_PROCESS_MEMORY | windows.JOB_OBJECT_LIMIT_ACTIVE_PROCESS
	info.BasicLimitInformation.ActiveProcessLimit = 1
	info.ProcessMemoryLimit = 256 << 20
	if _, e = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); e != nil {
		return fail(e)
	}
	cmd := exec.CommandContext(ctx, exe, "-sevenzip-worker")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "GOMEMLIMIT=128MiB", "GOMAXPROCS=1", "GOTRACEBACK=none")
	input, e := cmd.StdinPipe()
	if e != nil {
		return fail(e)
	}
	output, e := cmd.StdoutPipe()
	if e != nil {
		input.Close()
		return fail(e)
	}
	cmd.Stderr = io.Discard
	if e = cmd.Start(); e != nil {
		input.Close()
		output.Close()
		return fail(e)
	}
	child := &sevenZipProcess{cmd: cmd, output: output, job: job, cancel: cancel}
	abort := func(e error) (*sevenZipProcess, error) { input.Close(); child.close(); return nil, e }
	proc, e := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(cmd.Process.Pid))
	if e != nil {
		return abort(e)
	}
	e = windows.AssignProcessToJobObject(job, proc)
	windows.CloseHandle(proc)
	if e != nil {
		return abort(e)
	}
	e = model.WriteSevenZipRequest(input, p, extract, selection)
	ce := input.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return abort(e)
	}
	return child, nil
}
func readNativeArchive(ctx context.Context, p string, emit func(model.ArchiveProgress)) model.Archive {
	if model.ArchiveFormat(p) != "7z" {
		return model.LoadArchiveContext(ctx, p, emit)
	}
	if emit != nil {
		emit(model.ArchiveProgress{Stage: "Opening 7z in bounded reader"})
	}
	a := model.Archive{Path: p, Format: "7z"}
	child, e := startSevenZip(ctx, p, false, nil)
	if e == nil {
		defer child.close()
		a, e = model.ReadSevenZipResponse(child.output, p)
		if e == nil {
			e = child.finish()
		}
	}
	if e != nil {
		if ctx.Err() != nil {
			e = ctx.Err()
		}
		a.Error = e.Error()
		a.Entries = nil
	}
	return a
}
func extractNativeArchive(ctx context.Context, p, parent string, selection []string, emit func(model.ArchiveProgress)) (string, error) {
	if model.ArchiveFormat(p) != "7z" {
		return model.ExtractArchiveSelectionObserved(ctx, p, parent, selection, emit)
	}
	if emit != nil {
		emit(model.ArchiveProgress{Stage: "Checking 7z manifest and entry paths"})
	}
	child, e := startSevenZip(ctx, p, true, selection)
	if e != nil {
		return "", e
	}
	defer child.close()
	a, e := model.ReadSevenZipResponse(child.output, p)
	if e != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", e
	}
	return model.ExtractSevenZipResponse(ctx, p, parent, selection, a, child.output, child.finish, emit)
}
