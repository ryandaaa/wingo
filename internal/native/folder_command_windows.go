//go:build windows

package native

import (
	"errors"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

func commandPromptForFolder(ent model.Entry) (*exec.Cmd, error) {
	if !ent.Dir {
		return nil, errors.New("Choose an ordinary local folder")
	}
	if err := verifiedShellFile(ent); err != nil {
		return nil, err
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	// No PATH lookup, no shell interpolation, no command to run, and /D
	// suppresses the user's or machine's autorun commands.
	cmd := exec.Command(filepath.Join(sys, "cmd.exe"), "/D")
	cmd.Dir = ent.Path
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE}
	return cmd, nil
}

func (h *host) folderCommandAction(background bool) bool {
	if !ordinaryTrayToken(windows.GetCurrentProcessToken()) {
		h.state.Status = "Open an ordinary-user WinGo window first"
		return true
	}
	ent, ok := h.state.CommandFolder(background)
	if !ok {
		h.state.Status = "Open or select one local folder"
		return true
	}
	cmd, err := commandPromptForFolder(ent)
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		h.state.Status = err.Error()
		return true
	}
	_ = cmd.Process.Release()
	h.state.Menu.Items = nil
	h.state.Status = ""
	return true
}
