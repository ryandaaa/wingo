//go:build windows

package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var kernel = windows.NewLazySystemDLL("kernel32.dll")
var getMem = kernel.NewProc("K32GetProcessMemoryInfo")
var getSysTimes = kernel.NewProc("GetSystemTimes")

var categories = []string{"WinGo", "Explorer", "DWM", "StartMenuExperienceHost", "ShellExperienceHost", "SearchHost", "TextInputHost", "System"}

type memoryCounters struct {
	Size, Faults                                                                                                                   uint32
	PeakWorkingSet, WorkingSet, QuotaPeakPaged, QuotaPaged, QuotaPeakNonPaged, QuotaNonPaged, Pagefile, PeakPagefile, PrivateUsage uintptr
}
type snapshot struct {
	At          time.Time
	Groups      map[string]group
	Total, Idle uint64
	SystemOK    bool
}

func filetime(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }

func category(name, wingo string) string {
	switch {
	case strings.EqualFold(name, filepath.Base(wingo)):
		return "WinGo"
	case strings.EqualFold(name, "explorer.exe"):
		return "Explorer"
	case strings.EqualFold(name, "dwm.exe"):
		return "DWM"
	case strings.EqualFold(name, "StartMenuExperienceHost.exe"):
		return "StartMenuExperienceHost"
	case strings.EqualFold(name, "ShellExperienceHost.exe"):
		return "ShellExperienceHost"
	case strings.EqualFold(name, "SearchHost.exe") || strings.EqualFold(name, "SearchApp.exe"):
		return "SearchHost"
	case strings.EqualFold(name, "TextInputHost.exe"):
		return "TextInputHost"
	}
	return ""
}

func pathMatches(cat, actual, wingo, windir string) bool {
	actual, folder := strings.ToLower(filepath.Clean(actual)), strings.ToLower(filepath.Clean(windir))
	if cat == "WinGo" {
		return strings.EqualFold(actual, filepath.Clean(wingo))
	}
	if cat == "Explorer" {
		return actual == filepath.Join(folder, "explorer.exe")
	}
	if cat == "DWM" {
		return actual == filepath.Join(folder, "system32", "dwm.exe")
	}
	// Only allow Windows protected system-app locations, not arbitrary copies with the same basename.
	return strings.HasPrefix(actual, filepath.Join(folder, "systemapps")+string(filepath.Separator)) ||
		strings.HasPrefix(actual, filepath.Join(folder, "system32")+string(filepath.Separator))
}

func capture(wingo, windir string, session uint32) (snapshot, error) {
	s := snapshot{At: time.Now(), Groups: make(map[string]group)}
	var idle, k, u windows.Filetime
	if r, _, _ := getSysTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u))); r != 0 {
		s.Total = filetime(k) + filetime(u)
		s.Idle = filetime(idle)
		s.SystemOK = true
	}
	handle, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return s, err
	}
	defer windows.CloseHandle(handle)
	ent := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	if err = windows.Process32First(handle, &ent); err != nil {
		return s, err
	}
	for {
		name := windows.UTF16ToString(ent.ExeFile[:])
		cat := category(name, wingo)
		if cat != "" {
			var pSession uint32
			if windows.ProcessIdToSessionId(ent.ProcessID, &pSession) == nil && pSession == session {
				g := s.Groups[cat]
				h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, ent.ProcessID)
				if e != nil {
					g.Unverified++
				} else {
					buf := make([]uint16, 32768)
					n := uint32(len(buf))
					if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
						g.Unverified++
					} else if pathMatches(cat, windows.UTF16ToString(buf[:n]), wingo, windir) {
						p := process{ID: identity{PID: ent.ProcessID}}
						var start, end, pK, pU windows.Filetime
						if windows.GetProcessTimes(h, &start, &end, &pK, &pU) == nil {
							p.ID.Created = filetime(start)
							p.CPU = filetime(pK) + filetime(pU)
							p.CPUOK = true
						}
						pm := memoryCounters{Size: uint32(unsafe.Sizeof(memoryCounters{}))}
						// PROCESS_QUERY_LIMITED_INFORMATION is supported by GetProcessMemoryInfo
						// on Windows 10/11. Access failure remains unknown.
						if r, _, _ := getMem.Call(uintptr(h), uintptr(unsafe.Pointer(&pm)), unsafe.Sizeof(pm)); r != 0 {
							p.Private = uint64(pm.PrivateUsage)
							p.Working = uint64(pm.WorkingSet)
							p.MemoryOK = true
						}
						g.Processes = append(g.Processes, p)
					}
					windows.CloseHandle(h)
				}
				s.Groups[cat] = g
			}
		}
		if err = windows.Process32Next(handle, &ent); err != nil {
			if err != windows.ERROR_NO_MORE_FILES {
				return s, err
			}
			break
		}
	}
	return s, nil
}

func fmtNum(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ""
	}
	return strconv.FormatFloat(v, 'f', 3, 64)
}
func formatStats(v []float64) string {
	s, ok := summarize(v)
	if !ok {
		return "N/A (0 valid)"
	}
	n := 0
	for _, x := range v {
		if !math.IsNaN(x) && !math.IsInf(x, 0) {
			n++
		}
	}
	return fmt.Sprintf("%.3f / %.3f / %.3f (%d/%d valid)", s.Median, s.P95, s.Mean, n, len(v))
}

type series struct{ cpu, private, working, counts []float64 }

func fail(message string) { fmt.Fprintln(os.Stderr, message); os.Exit(1) }

func main() {
	mode := flag.String("mode", "", "stock, brutal or overlay (user supplied; measured, not changed)")
	warmup := flag.Int("warmup", 30, "warm-up seconds")
	duration := flag.Int("duration", 60, "sample duration seconds")
	interval := flag.Int("interval", 1, "sampling interval seconds")
	repetitions := flag.Int("reps", 1, "repetitions")
	exe, _ := os.Executable()
	wingo := flag.String("wingo", filepath.Join(filepath.Dir(exe), "WinGo.exe"), "actual WinGo executable (path never written to report)")
	out := flag.String("out", ".", "local output parent directory")
	flag.Parse()
	*mode = strings.ToLower(*mode)
	if (*mode != "stock" && *mode != "brutal" && *mode != "overlay") || *warmup < 0 || *warmup > 600 || *duration < 1 || *duration > 3600 || *interval < 1 || *interval > 60 || *duration%*interval != 0 || *repetitions < 1 || *repetitions > 10 {
		fail("Invalid options. Use -help. Mode must be stock, brutal, or overlay.")
	}
	abs, err := filepath.Abs(*wingo)
	if err != nil {
		fail("Invalid WinGo executable location.")
	}
	// Resolve junctions/symlinks where available without logging the location.
	if resolved, e := filepath.EvalSymlinks(abs); e == nil {
		abs = resolved
	}
	var session uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session) != nil {
		fail("Cannot identify current Windows session.")
	}
	windir, err := windows.GetWindowsDirectory()
	if err != nil {
		fail("Cannot identify Windows directory.")
	}
	cores := int(windows.GetActiveProcessorCount(0xffff))
	if cores < 1 {
		fail("Cannot identify logical processor count.")
	}
	dir, err := os.MkdirTemp(*out, "WinGo-measure-"+*mode+"-")
	if err != nil {
		fail("Cannot create output folder. Choose a writable local directory.")
	}
	f, err := os.Create(filepath.Join(dir, "samples.csv"))
	if err != nil {
		fail("Cannot create local CSV.")
	}
	w := csv.NewWriter(f)
	header := []string{"mode", "repeat", "sample", "elapsed_seconds", "interval_seconds", "group", "verified_processes", "unverified_candidates", "cpu_known_processes", "memory_known_processes", "cpu_percent_all_logical_cores", "private_MiB", "working_set_MiB"}
	if w.Write(header) != nil {
		fail("Cannot write CSV.")
	}
	data := map[string]*series{}
	for _, c := range categories {
		data[c] = new(series)
	}
	fmt.Printf("Measuring %s, %d logical processors, %ds warm-up + %ds measurement x %d.\nKeep this window open and use the same workload in each mode.\n", *mode, cores, *warmup, *duration, *repetitions)
	for rep := 1; rep <= *repetitions; rep++ {
		fmt.Printf("Trial %d/%d: warming up...\n", rep, *repetitions)
		time.Sleep(time.Duration(*warmup) * time.Second)
		prev, e := capture(abs, windir, session)
		if e != nil {
			fail("Cannot read process snapshot.")
		}
		start := prev.At
		for i := 1; i <= *duration / *interval; i++ {
			if wait := time.Until(start.Add(time.Duration(i*(*interval)) * time.Second)); wait > 0 {
				time.Sleep(wait)
			}
			now, e := capture(abs, windir, session)
			if e != nil {
				fail("Cannot read process snapshot.")
			}
			delta := now.At.Sub(prev.At).Seconds()
			for _, c := range categories {
				m := summarizeGroup(prev.Groups[c], now.Groups[c], delta, cores)
				count, unknown, ck, mk := strconv.Itoa(m.Count), strconv.Itoa(m.Unknown), strconv.Itoa(m.CPUKnown), strconv.Itoa(m.MemoryKnown)
				cv := float64(m.Count)
				if c == "System" {
					m.CPU, m.Private, m.Working = math.NaN(), math.NaN(), math.NaN()
					if now.SystemOK && prev.SystemOK && now.Total > prev.Total && now.Idle >= prev.Idle && now.Idle-prev.Idle <= now.Total-prev.Total {
						m.CPU = 100 * (1 - float64(now.Idle-prev.Idle)/float64(now.Total-prev.Total))
					}
					count, unknown, ck, mk = "", "", "", ""
					cv = math.NaN()
				}
				v := data[c]
				v.cpu = append(v.cpu, m.CPU)
				v.private = append(v.private, m.Private)
				v.working = append(v.working, m.Working)
				v.counts = append(v.counts, cv)
				row := []string{*mode, strconv.Itoa(rep), strconv.Itoa(i), fmtNum(now.At.Sub(start).Seconds()), fmtNum(delta), c, count, unknown, ck, mk, fmtNum(m.CPU), fmtNum(m.Private), fmtNum(m.Working)}
				if w.Write(row) != nil {
					fail("Cannot write CSV.")
				}
			}
			w.Flush()
			if w.Error() != nil {
				fail("Cannot flush CSV.")
			}
			prev = now
		}
		fmt.Printf("Trial %d completed.\n", rep)
	}
	if e := f.Close(); e != nil {
		fail("Cannot close CSV.")
	}
	var report strings.Builder
	fmt.Fprintf(&report, "WinGo local performance sample\nMode label: %s (user supplied)\nLogical cores: %d | warm-up %ds | duration %ds | interval %ds | trials %d\nMetrics: median / p95 / mean (valid samples)\n\n", *mode, cores, *warmup, *duration, *interval, *repetitions)
	for _, c := range categories {
		v := data[c]
		fmt.Fprintf(&report, "%s\n  CPU %%: %s\n", c, formatStats(v.cpu))
		if c != "System" {
			fmt.Fprintf(&report, "  Private MiB: %s\n  Working-set MiB: %s\n  Verified process count: %s\n", formatStats(v.private), formatStats(v.working), formatStats(v.counts))
		}
	}
	fmt.Fprintln(&report, "\nEmpty CSV values/N/A mean unknown, not zero. CPU samples exclude churn or unverified candidates; memory sums require complete verified coverage. Short-lived processes between snapshots can be missed. Working sets may count shared pages more than once. Windows companions are reported separately; system CPU covers the whole system (including benchmark overhead).")
	if err = os.WriteFile(filepath.Join(dir, "report.txt"), []byte(report.String()), 0600); err != nil {
		fail("Cannot write report. CSV is still available.")
	}
	fmt.Print(report.String())
	fmt.Println("\nSaved samples.csv and report.txt in:", filepath.Base(dir))
}
