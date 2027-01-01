//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/winmem"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var pGetSystemTimes = kernel32.NewProc("GetSystemTimes")
var pGlobalMemory = kernel32.NewProc("GlobalMemoryStatusEx")
var pTaskIO = kernel32.NewProc("GetProcessIoCounters")
var pTaskCritical = kernel32.NewProc("IsProcessCritical")

type taskIOCounters struct{ ReadOps, WriteOps, OtherOps, ReadBytes, WriteBytes, OtherBytes uint64 }

type taskWindowObservation struct{ hwnd uintptr }

var taskWindowsContexts callbackRegistry[map[uint32][]taskWindowObservation]
var taskEnumCallback = syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
	windowsByPID, ok := taskWindowsContexts.get(lparam)
	if !ok {
		return 0
	}
	visible, _, _ := pVisible.Call(hwnd)
	n, _, _ := pGetWindowTextLen.Call(hwnd)
	if visible == 0 || n == 0 {
		return 1
	}
	var pid uint32
	tid, _, _ := pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if tid == 0 || pid == 0 {
		return 1
	}
	// Keep only window handles, not titles. A title is queried later only
	// after the process image is verified as this exact executable.
	observations, exists := (*windowsByPID)[pid]
	if !exists && len(*windowsByPID) >= 8192 {
		return 1
	}
	if len(observations) < 8 {
		observations = append(observations, taskWindowObservation{hwnd})
	}
	(*windowsByPID)[pid] = observations
	return 1
})

func taskImagePath(ph windows.Handle) string {
	var path [32768]uint16
	n := uint32(len(path))
	if windows.QueryFullProcessImageName(ph, 0, &path[0], &n) != nil || n == 0 || n >= uint32(len(path)) {
		return ""
	}
	return windows.UTF16ToString(path[:n])
}
func verifiedTaskImage(ph windows.Handle, p model.Process, own string) bool {
	if own == "" || p.Created == 0 || !strings.EqualFold(filepath.Base(own), p.Name) {
		return false
	}
	pid, e := windows.GetProcessId(ph)
	var create, exit, k, u windows.Filetime
	return e == nil && pid == p.PID && windows.GetProcessTimes(ph, &create, &exit, &k, &u) == nil && ticks(create) == p.Created && strings.EqualFold(taskImagePath(ph), own)
}
func verifiedTaskRole(ph windows.Handle, p model.Process, own string, observations []taskWindowObservation) string {
	if !verifiedTaskImage(ph, p, own) {
		return ""
	}
	return taskRoleFromWindows(p, observations)
}
func taskRoleFromWindows(p model.Process, observations []taskWindowObservation) string {
	role := ""
	for _, o := range observations {
		var pid uint32
		tid, _, _ := pWindowPID.Call(o.hwnd, uintptr(unsafe.Pointer(&pid)))
		if tid == 0 || pid != p.PID {
			continue
		}
		n, _, _ := pGetWindowTextLen.Call(o.hwnd)
		if n == 0 || n > 64 {
			continue
		}
		title := windowTitle(o.hwnd)
		var again uint32
		tid2, _, _ := pWindowPID.Call(o.hwnd, uintptr(unsafe.Pointer(&again)))
		if tid2 != tid || again != pid {
			continue
		}
		if name, _, ok := model.InternalAppFromTitle(title); ok {
			if role != "" && role != name {
				return ""
			}
			role = name
		}
	}
	return role
}

type memoryStatus struct {
	Size, Load                                                                            uint32
	TotalPhys, AvailPhys, TotalPage, AvailPage, TotalVirtual, AvailVirtual, AvailExtended uint64
}

func ticks(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }
func observeTaskWindows() map[uint32][]taskWindowObservation {
	windowsByPID := map[uint32][]taskWindowObservation{}
	ctx := taskWindowsContexts.add(&windowsByPID)
	defer taskWindowsContexts.remove(ctx)
	pEnumWindows.Call(taskEnumCallback, ctx)
	return windowsByPID
}
func processSnapshot() model.ProcessSnapshot {
	out := model.ProcessSnapshot{Time: time.Now()}
	windowsByPID := observeTaskWindows()
	own := taskImagePath(windows.CurrentProcess())
	var idle, kernel, user windows.Filetime
	if r, _, _ := pGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); r != 0 {
		out.TotalTicks = ticks(kernel) + ticks(user)
		out.IdleTicks = ticks(idle)
	}
	mem := memoryStatus{Size: uint32(unsafe.Sizeof(memoryStatus{}))}
	if r, _, _ := pGlobalMemory.Call(uintptr(unsafe.Pointer(&mem))); r != 0 {
		out.MemoryTotal = mem.TotalPhys
		out.MemoryAvailable = mem.AvailPhys
	}
	snap, err := windows.CreateToolhelp32Snapshot(2, 0)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	defer windows.CloseHandle(snap)
	ent := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	if err = windows.Process32First(snap, &ent); err != nil {
		out.Error = err.Error()
		return out
	}
	for i := 0; i < 8192; i++ {
		p := model.Process{Name: windows.UTF16ToString(ent.ExeFile[:]), PID: ent.ProcessID, ParentPID: ent.ParentProcessID, Threads: ent.Threads, App: len(windowsByPID[ent.ProcessID]) > 0}
		if h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, p.PID); err == nil {
			var create, exit, k, u windows.Filetime
			if windows.GetProcessTimes(h, &create, &exit, &k, &u) == nil {
				p.Created = ticks(create)
				p.CPUTicks = ticks(k) + ticks(u)
			}
			p.Self = p.PID == windows.GetCurrentProcessId()
			p.WinGoOwned = verifiedTaskImage(h, p, own)
			if p.WinGoOwned {
				p.InternalRole = taskRoleFromWindows(p, windowsByPID[p.PID])
			}
			// Only private resident bytes belong in the Memory column. Never
			// substitute total working set or private commit on older systems.
			mem := winmem.ReadProcess(h)
			if mem.CommitAndWorkingSetKnown {
				p.WorkingSet = mem.WorkingSet
				p.PrivateCommit = mem.PrivateCommit
				p.CommitAndWorkingSetKnown = true
			}
			if mem.PrivateWorkingSetKnown {
				p.MemoryKnown = true
				p.Memory = mem.PrivateWorkingSet
			}
			readTaskIO(h, &p)
			windows.CloseHandle(h)
		}

		out.Processes = append(out.Processes, p)
		if err := windows.Process32Next(snap, &ent); err != nil {
			break
		}
	}
	return out
}
func (h *host) requestTasks() {
	if h.tasksBusy || h.state.TaskPaused || h.state.TaskTab == "Startup apps" && h.state.TaskBootView {
		return
	}
	h.tasksBusy = true
	if h.tasksResult == nil {
		h.tasksResult = make(chan model.ProcessSnapshot, 1)
	}
	ch, hwnd := h.tasksResult, h.hwnd
	startup := h.state.TaskTab == "Startup apps"
	go func() {
		s := processSnapshot()
		h.taskPDH.sample(&s)
		if startup {
			s.Startup = readStartupEntries()
		}
		ch <- s
		pPostMessage.Call(hwnd, 0x8017, 0, 0)
	}()
}
func (h *host) applyTasks() {
	select {
	case s := <-h.tasksResult:
		h.tasksBusy = false
		if h.state.TaskPaused {
			return
		}
		if s.Startup == nil {
			s.Startup = h.state.Tasks.Startup
		}
		h.state.Tasks = model.CompareProcesses(h.state.Tasks, s)
		h.state.TaskHistory = append(h.state.TaskHistory, h.state.Tasks.Sample())
		if h.state.TaskSelected != 0 {
			for _, p := range h.state.Tasks.Processes {
				if p.PID == h.state.TaskSelected && p.Created == h.state.TaskSelectedCreated {
					h.state.TaskProcessHistory = append(h.state.TaskProcessHistory, processTaskSample(p, h.state.Tasks.MemoryTotal))
					if len(h.state.TaskProcessHistory) > 60 {
						h.state.TaskProcessHistory = h.state.TaskProcessHistory[len(h.state.TaskProcessHistory)-60:]
					}
					break
				}
			}
		}

		if len(h.state.TaskHistory) > 60 {
			h.state.TaskHistory = h.state.TaskHistory[len(h.state.TaskHistory)-60:]
		}

	default:
	}
}

func readTaskIO(h windows.Handle, p *model.Process) {
	var io taskIOCounters
	if r, _, _ := pTaskIO.Call(uintptr(h), uintptr(unsafe.Pointer(&io))); r != 0 {
		p.IOBytes = io.ReadBytes + io.WriteBytes
		p.IOCounterKnown = true
	}
}
func readStartupEntries() []model.StartupEntry {
	out := []model.StartupEntry{}
	for _, k := range []struct {
		root  registry.Key
		label string
	}{{registry.CURRENT_USER, "Current user"}, {registry.LOCAL_MACHINE, "All users"}} {
		for _, path := range []string{`Software\Microsoft\Windows\CurrentVersion\Run`, `Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Run`} {
			key, e := registry.OpenKey(k.root, path, registry.QUERY_VALUE)
			if e != nil {
				continue
			}
			names, _ := key.ReadValueNames(256)
			for _, n := range names {
				if v, _, e := key.GetStringValue(n); e == nil {
					out = append(out, model.StartupEntry{Name: n, Source: k.label + " Run", Command: v})
				}
			}
			key.Close()
		}
	}
	for _, env := range []string{"APPDATA", "ProgramData"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		folder := filepath.Join(base, "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
		entries, _ := os.ReadDir(folder)
		for i, v := range entries {
			if i >= 256 {
				break
			}
			if !v.IsDir() && v.Name() != "desktop.ini" {
				out = append(out, model.StartupEntry{Name: v.Name(), Command: filepath.Join(folder, v.Name()), Source: "Startup folder"})
			}
		}
	}
	return out
}
func (h *host) taskAction(a string) bool {
	s := h.state
	if s.TaskTreeAction(a) {
		return true
	}
	switch a {
	case "task:boot-history":
		s.TaskBootView = true
		s.TaskScroll = 0
		s.TaskQuery = ""
		if !s.TaskBoot.Loading && len(s.TaskBoot.Samples) == 0 && len(s.TaskBoot.Impacts) == 0 {
			h.requestBootHistory()
		}
	case "task:boot-back":
		s.TaskBootView = false
		h.requestTasks()
		s.TaskScroll = 0
		s.TaskQuery = ""
	case "task:boot-refresh":
		h.requestBootHistory()
	case "task:boot-cancel":
		if h.taskBootCancel != nil {
			s.TaskBoot.CancelRequested = true
			h.taskBootCancel()
		}

	case "task:theme":
		s.Dark = !s.Dark
		h.savePreferences("theme")
	case "task:pause":
		s.TaskPaused = !s.TaskPaused
		if !s.TaskPaused {
			h.requestTasks()
		}
	case "task:focus":
		s.TaskCompare = false
	case "task:compare":
		s.TaskCompare = true
	case "task:apps":
		s.TaskAppsCollapsed = !s.TaskAppsCollapsed
		s.TaskScroll = 0
	case "task:background":
		s.TaskBackgroundCollapsed = !s.TaskBackgroundCollapsed
		s.TaskScroll = 0
	case "task:close-detail":
		s.TaskSelected = 0
		s.TaskSelectedCreated = 0
		s.TaskDetailScroll = 0
	case "task:startup-settings":
		if e := shellOpen("ms-settings:startupapps", h.hwnd); e != nil {
			s.Status = e.Error()
		}
	case "task:end":
		for _, p := range s.Tasks.Processes {
			if p.PID == s.TaskSelected && p.Created == s.TaskSelectedCreated {
				if !p.CanEndTask() || p.PID == uint32(os.Getpid()) {
					s.Status = "Only a verified user application can be ended"
					return true
				}
				title, _ := windows.UTF16PtrFromString("End task")
				prompt, _ := windows.UTF16PtrFromString("End " + p.PresentationName() + "? Unsaved changes may be lost.")
				if v, _, _ := pNoteMessage.Call(h.hwnd, uintptr(unsafe.Pointer(prompt)), uintptr(unsafe.Pointer(title)), 0x34|0x100); v != 6 {
					return true
				}
				ph, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, p.PID)
				if e != nil {
					s.Status = e.Error()
					return true
				}
				defer windows.CloseHandle(ph)
				var create, ex, k, u windows.Filetime
				if windows.GetProcessTimes(ph, &create, &ex, &k, &u) != nil || ticks(create) != p.Created {
					s.Status = "Process identity changed"
					return true
				}
				var critical uint32
				if pTaskCritical.Find() != nil {
					s.Status = "Unable to verify critical process"
					return true
				}
				if ok, _, _ := pTaskCritical.Call(uintptr(ph), uintptr(unsafe.Pointer(&critical))); ok == 0 || critical != 0 {
					s.Status = "Protected or critical process"
					return true
				}
				var token windows.Token
				if windows.OpenProcessToken(ph, windows.TOKEN_QUERY, &token) != nil {
					s.Status = "Unable to verify process owner"
					return true
				}
				defer token.Close()
				owner, e1 := token.GetTokenUser()
				self, e2 := windows.GetCurrentProcessToken().GetTokenUser()
				if e1 != nil || e2 != nil || owner.User.Sid == nil || self.User.Sid == nil || !owner.User.Sid.Equals(self.User.Sid) {
					s.Status = "Process belongs to another user"
					return true
				}
				var session, ownSession uint32
				if windows.ProcessIdToSessionId(p.PID, &session) != nil || windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &ownSession) != nil || session != ownSession {
					s.Status = "Process belongs to another session"
					return true
				}
				path, own := taskImagePath(ph), taskImagePath(windows.CurrentProcess())
				if path == "" || own == "" || !strings.EqualFold(filepath.Base(path), p.Name) {
					s.Status = "Unable to verify process executable"
					return true
				}
				if strings.EqualFold(filepath.Base(path), filepath.Base(own)) && !strings.EqualFold(path, own) {
					s.Status = "Another copy of WinGo is protected"
					return true
				}
				if strings.EqualFold(path, own) {
					liveRole := taskRoleFromWindows(p, observeTaskWindows()[p.PID])
					if liveRole == "" || liveRole != p.InternalRole {
						s.Status = "WinGo shell or recovery process is protected"
						return true
					}
				}
				if e = windows.TerminateProcess(ph, 1); e != nil {
					s.Status = e.Error()
				} else {
					status, waitErr := windows.WaitForSingleObject(ph, 0)
					if waitErr == nil && status == windows.WAIT_OBJECT_0 {
						s.Status = "Ended " + p.PresentationName()
					} else {
						s.Status = "End requested; waiting for process exit"
					}
					s.TaskSelected = 0
					s.TaskSelectedCreated = 0
					h.requestTasks()
				}
				return true
			}
		}
	default:
		if v, ok := strings.CutPrefix(a, "task:tab:"); ok {
			s.TaskTab = v
			s.Status = ""
			s.TaskScroll = 0
			s.TaskSelected = 0
			if v == "Startup apps" {
				h.requestTasks()
			}
			return true
		}
		if v, ok := strings.CutPrefix(a, "task:metric:"); ok {
			s.TaskMetric = v
			s.TaskDetailScroll = 0
			return true
		}
		if v, ok := strings.CutPrefix(a, "task:locate:"); ok {
			return h.taskExecutableAction(v, false)
		}
		if v, ok := strings.CutPrefix(a, "task:copy-exe:"); ok {
			return h.taskExecutableAction(v, true)
		}
		if v, ok := strings.CutPrefix(a, "task:select:"); ok {
			p, valid := s.ResolveTaskProcess(v)
			if valid {
				s.Status = ""
				s.TaskSelected = p.PID
				s.TaskSelectedCreated = p.Created
				s.TaskDetailScroll = 0
				s.TaskProcessHistory = []model.TaskSample{processTaskSample(p, s.Tasks.MemoryTotal)}
			}
			return true
		}
		return false
	}
	return true
}

var _ = fmt.Sprint

func processTaskSample(p model.Process, total uint64) model.TaskSample {
	v := model.TaskSample{CPU: p.CPU, CPUKnown: p.CPUKnown, IO: p.IO, IOKnown: p.IOKnown, Network: p.Network, NetworkKnown: p.NetworkKnown, GPU: p.GPU, GPUKnown: p.GPUKnown}
	if total > 0 && p.MemoryKnown {
		v.Memory = 100 * float64(p.Memory) / float64(total)
		v.MemoryKnown = true
	}
	return v
}
