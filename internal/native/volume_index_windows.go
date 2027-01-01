//go:build windows

package native

import (
	"context"
	"encoding/binary"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const fsctlEnumMFT = 0x000900b3
const fsctlQueryJournal = 0x000900f4

func localIndexVolumes() []string {
	mask, e := windows.GetLogicalDrives()
	if e != nil {
		return nil
	}
	var out []string
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		p := fmt.Sprintf("%c:\\", 'A'+i)
		w, _ := windows.UTF16PtrFromString(p)
		if windows.GetDriveType(w) == 3 {
			out = append(out, p)
		}
	}
	return out
}
func indexVolumeFS(root string) string {
	p, e := windows.UTF16PtrFromString(root)
	if e != nil {
		return ""
	}
	var fs [32]uint16
	if e = windows.GetVolumeInformation(p, nil, 0, nil, nil, nil, &fs[0], uint32(len(fs))); e != nil {
		return ""
	}
	return windows.UTF16ToString(fs[:])
}
func indexExcludePath() (string, error) {
	dir, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(dir, "WinGo", "search-exclude.txt"), nil
}

func readIndexExclusions(path string) []string {
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() > 64<<10 {
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	live, e := f.Stat()
	if e != nil || !live.Mode().IsRegular() || !os.SameFile(info, live) {
		return nil
	}
	b, e := io.ReadAll(io.LimitReader(f, (64<<10)+1))
	if e != nil || len(b) > 64<<10 {
		return nil
	}
	return model.IndexExcludeRules(string(b))
}

func indexExcludeFile() []string {
	path, e := indexExcludePath()
	if e != nil {
		return nil
	}
	return readIndexExclusions(path)
}

func createIndexExclusions(path string) error {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	if info, e := os.Lstat(path); e == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("Exclusion path is not a normal file")
		}
		return nil
	} else if !os.IsNotExist(e) {
		return e
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, write := f.WriteString("# WinGo search exclusions — one path or folder name per line\r\n# Examples (remove the # to enable):\r\n# C:\\Private\r\n# node_modules\r\n# D:\r\n# Rebuild the index after changing rules.\r\n")
	closeErr := f.Close()
	if write != nil {
		return write
	}
	return closeErr
}

func (h *host) openIndexExclusions() bool {
	if !h.state.NativeMode || !h.state.Explorer.ReadOnly {
		return true
	}
	path, e := indexExcludePath()
	if e == nil {
		e = createIndexExclusions(path)
	}
	if e == nil {
		e = shellOpen(path, h.hwnd)
	}
	if e != nil {
		h.state.Status = e.Error()
	} else {
		h.state.Status = "Save exclusions, then rebuild the index"
		h.state.IndexRevision++
		h.state.Panel = ""
		h.state.Focus = ""
	}
	return true
}

func readNTFSVolume(ctx context.Context, root string, limit int, rules []string, progress func(model.IndexProgress)) (model.FileIndex, model.VolumeIndexStat, error) {
	stat := model.VolumeIndexStat{Root: root, Backend: "NTFS MFT"}
	volume := filepath.VolumeName(root)
	if len(volume) != 2 {
		return model.FileIndex{}, stat, fmt.Errorf("unsupported volume")
	}
	p, e := windows.UTF16PtrFromString(`\\.\` + volume)
	if e != nil {
		return model.FileIndex{}, stat, e
	}
	h, e := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
	if e != nil {
		return model.FileIndex{}, stat, e
	}
	defer windows.CloseHandle(h)
	// Query the existing journal only; never create/resize/delete a journal or
	// change volume settings. A normal-user handle may be denied.
	journal := make([]byte, 80)
	var n uint32
	if e = windows.DeviceIoControl(h, fsctlQueryJournal, nil, 0, &journal[0], uint32(len(journal)), &n, nil); e == nil && n >= 24 {
		stat.JournalID = binary.LittleEndian.Uint64(journal)
		stat.NextUSN = int64(binary.LittleEndian.Uint64(journal[16:]))
	}
	var input [24]byte
	binary.LittleEndian.PutUint64(input[16:], math.MaxInt64)
	buf := make([]byte, 1<<20)
	records := make(map[uint64]model.NTFSName, min(limit*2, model.NTFSRecordLimit))
	last := time.Now()
	cursor := uint64(0)
	partial := false
	for {
		if ctx.Err() != nil {
			return model.FileIndex{Root: root, Canceled: true}, stat, ctx.Err()
		}
		if len(records) >= min(model.NTFSRecordLimit, max(10000, limit*2)) {
			partial = true
			break
		}
		binary.LittleEndian.PutUint64(input[:], cursor)
		n = 0
		e = windows.DeviceIoControl(h, fsctlEnumMFT, &input[0], uint32(len(input)), &buf[0], uint32(len(buf)), &n, nil)
		if e == windows.ERROR_HANDLE_EOF {
			break
		}
		if e != nil {
			return model.FileIndex{}, stat, e
		}
		if n < 8 || int(n) > len(buf) {
			return model.FileIndex{}, stat, fmt.Errorf("invalid MFT response")
		}
		next, items, e := model.ParseNTFSNames(buf[:n])
		if e != nil {
			return model.FileIndex{}, stat, e
		}
		for _, v := range items {
			if len(records) >= model.NTFSRecordLimit {
				partial = true
				break
			}
			records[v.ID] = v
		}
		if next <= cursor {
			return model.FileIndex{}, stat, fmt.Errorf("MFT cursor did not advance")
		}
		cursor = next
		if progress != nil && time.Since(last) >= 100*time.Millisecond {
			progress(model.IndexProgress{Indexed: len(records), Inspected: len(records)})
			last = time.Now()
		}
	}
	idx := model.ResolveNTFSIndex(ctx, root, records, rules, limit, progress)
	idx.Partial = idx.Partial || partial
	if stat.JournalID != 0 && len(records) <= 300000 && !partial {
		idx.NTFSRecords = map[string]map[uint64]model.NTFSName{root: records}
	}
	stat.Indexed = len(idx.Entries)
	stat.Skipped = idx.Skipped
	stat.Partial = idx.Partial
	if idx.Canceled {
		return idx, stat, ctx.Err()
	}
	return idx, stat, nil
}
func buildVolumeIndex(ctx context.Context, progress func(model.IndexProgress)) model.FileIndex {
	result := model.FileIndex{Root: "Local drives"}
	vols := localIndexVolumes()
	if len(vols) == 0 {
		result.Err = "No fixed local drives available"
		return result
	}
	rules := indexExcludeFile()
	const budget = 500000
	per := max(10000, budget/len(vols))
	home, _ := os.UserHomeDir()
	seen := map[string]bool{}
	for _, root := range vols {
		if ctx.Err() != nil {
			result.Canceled = true
			result.Partial = true
			return result
		}
		limit := min(per, budget-len(result.Entries))
		if limit <= 0 {
			result.Partial = true
			break
		}
		base := len(result.Entries)
		skipped := result.Skipped
		publish := func(p model.IndexProgress) {
			p.Indexed += base
			p.Inspected += base
			p.Skipped += skipped
			if progress != nil {
				progress(p)
			}
		}
		var idx model.FileIndex
		var stat model.VolumeIndexStat
		var err error
		if strings.EqualFold(indexVolumeFS(root), "NTFS") {
			idx, stat, err = readNTFSVolume(ctx, root, limit, rules, publish)
		} else {
			err = fmt.Errorf("non-NTFS volume")
		}
		if err != nil && ctx.Err() == nil {
			stat = model.VolumeIndexStat{Root: root, Backend: "Accessible folder walk", Partial: true}
			idx = model.FileIndex{Root: root, Partial: true}
			// Normal-user MFT access often requires administrator privileges. Do not
			// elevate silently, alter services, or synthesize a raw index. Walk accessible
			// local folders instead, prioritizing the actual user profile on system drive.
			roots := []string{root}
			if home != "" && strings.EqualFold(filepath.VolumeName(home), filepath.VolumeName(root)) {
				roots = []string{home, root}
			}
			for _, folder := range roots {
				remaining := limit - len(idx.Entries)
				if remaining <= 0 || ctx.Err() != nil {
					break
				}
				fs, _, e := openLocalIndexRoot(folder)
				if e != nil {
					idx.Skipped++
					continue
				}
				n := len(idx.Entries)
				walk := model.BuildIndexFromRootFiltered(ctx, folder, fs, min(250000, remaining), func(p model.IndexProgress) { p.Indexed += n; p.Inspected += n; publish(p) }, func(path string) bool {
					if model.IndexExcluded(path, rules) {
						return true
					}
					if strings.EqualFold(folder, root) && home != "" && strings.EqualFold(path, home) {
						return true
					}
					return false
				})
				fs.Close()
				idx.Skipped += walk.Skipped
				for _, v := range walk.Entries {
					idx.Entries = append(idx.Entries, v)
					if len(idx.Entries) >= limit {
						break
					}
				}
			}
			stat.Indexed = len(idx.Entries)
			stat.Skipped = idx.Skipped
		}
		if ctx.Err() != nil {
			result.Canceled = true
			result.Partial = true
			return result
		}
		for _, v := range idx.Entries {
			k := strings.ToLower(v.Path)
			if seen[k] {
				continue
			}
			seen[k] = true
			if model.IndexExcluded(v.Path, rules) {
				continue
			}
			result.Entries = append(result.Entries, v)
			if len(result.Entries) >= budget {
				result.Partial = true
				break
			}
		}
		result.Volumes = append(result.Volumes, stat)
		if len(idx.NTFSRecords) > 0 {
			if result.NTFSRecords == nil {
				result.NTFSRecords = map[string]map[uint64]model.NTFSName{}
			}
			for k, v := range idx.NTFSRecords {
				result.NTFSRecords[k] = v
			}
		}
		result.Skipped += idx.Skipped
		result.Partial = result.Partial || idx.Partial || stat.Partial
		publish(model.IndexProgress{Indexed: len(idx.Entries), Inspected: len(idx.Entries), Skipped: idx.Skipped})
	}
	result.Finished = time.Now()
	if len(result.Volumes) == 0 {
		result.Err = "No local volumes indexed"
	}
	return result
}

// Raw MFT names are candidates, not permission grants. Before display and
// opening, verify each normal-user ancestor can actually list contents and
// use a confined parent Root. No reparse/offline traversal.
func volumeParentAllowed(path string, memo map[string]bool) bool {
	return volumeParentAllowedDepth(path, memo, 0)
}
func volumeParentAllowedDepth(path string, memo map[string]bool, depth int) bool {
	if depth > 64 {
		return false
	}
	path = filepath.Clean(path)
	key := strings.ToLower(path)
	if v, ok := memo[key]; ok {
		return v
	}
	root := filepath.VolumeName(path) + `\`
	if len(root) != 3 || !filepath.IsAbs(path) {
		memo[key] = false
		return false
	}
	if !strings.EqualFold(path, root) {
		parent := filepath.Dir(path)
		if parent == path || !volumeParentAllowedDepth(parent, memo, depth+1) {
			memo[key] = false
			return false
		}
	}
	h, _, e := recycleOpen(path, windows.FILE_LIST_DIRECTORY|windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, true)
	if e != nil {
		memo[key] = false
		return false
	}
	windows.CloseHandle(h)
	memo[key] = true
	return true
}
func verifyVolumeEntry(path string, memo map[string]bool) bool {
	if !volumeParentAllowed(filepath.Dir(path), memo) {
		return false
	}
	fs, _, e := openLocalIndexRoot(filepath.Dir(path))
	if e != nil {
		return false
	}
	defer fs.Close()
	info, e := fs.Lstat(filepath.Base(path))
	return e == nil && model.IndexItemAllowed(info)
}

// Refresh only on explicitly indexed volumes whose existing journal can still
// supply the gap. A disabled/reset/wrapped journal requests rebuild instead.
func readNTFSChanges(ctx context.Context, stat model.VolumeIndexStat, records map[uint64]model.NTFSName) (map[uint64]model.NTFSName, model.VolumeIndexStat, error) {
	root := stat.Root
	volume := filepath.VolumeName(root)
	if len(volume) != 2 {
		return nil, stat, fmt.Errorf("unsupported volume")
	}
	p, e := windows.UTF16PtrFromString(`\\.\` + volume)
	if e != nil {
		return nil, stat, e
	}
	h, e := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
	if e != nil {
		return nil, stat, e
	}
	defer windows.CloseHandle(h)
	var journal [80]byte
	var n uint32
	if e = windows.DeviceIoControl(h, fsctlQueryJournal, nil, 0, &journal[0], uint32(len(journal)), &n, nil); e != nil || n < 32 {
		return nil, stat, fmt.Errorf("journal unavailable; rebuild")
	}
	id := binary.LittleEndian.Uint64(journal[:8])
	first := int64(binary.LittleEndian.Uint64(journal[8:16]))
	target := int64(binary.LittleEndian.Uint64(journal[16:24]))
	lowest := int64(binary.LittleEndian.Uint64(journal[24:32]))
	if id != stat.JournalID || stat.NextUSN < max(first, lowest) || stat.NextUSN > target {
		return nil, stat, fmt.Errorf("journal reset or wrapped; rebuild")
	}
	if stat.NextUSN == target {
		return records, stat, nil
	}
	made := make(map[uint64]model.NTFSName, len(records))
	for k, v := range records {
		made[k] = v
	}
	var input [40]byte
	binary.LittleEndian.PutUint32(input[8:12], ^uint32(0))
	binary.LittleEndian.PutUint64(input[32:40], id)
	cursor := stat.NextUSN
	buf := make([]byte, 1<<20)
	changed := 0
	for cursor < target {
		if e = ctx.Err(); e != nil {
			return nil, stat, e
		}
		binary.LittleEndian.PutUint64(input[:8], uint64(cursor))
		n = 0
		e = windows.DeviceIoControl(h, 0x000900bb, &input[0], uint32(len(input)), &buf[0], uint32(len(buf)), &n, nil)
		if e != nil || n < 8 || int(n) > len(buf) {
			return nil, stat, fmt.Errorf("journal read failed; rebuild")
		}
		next, items, e := model.ParseNTFSNames(buf[:n])
		if e != nil || int64(next) <= cursor {
			return nil, stat, fmt.Errorf("journal response invalid; rebuild")
		}
		model.ApplyNTFSChanges(made, items)
		changed += len(items)
		cursor = int64(next)
		if len(made) > model.NTFSRecordLimit || changed > 50000 {
			return nil, stat, fmt.Errorf("journal change limit; rebuild")
		}
	}
	stat.NextUSN = cursor
	return made, stat, nil
}
func refreshIndexedVolumes(ctx context.Context, old model.FileIndex, progress func(model.IndexProgress)) model.FileIndex {
	r := model.FileIndex{Root: old.Root, Partial: old.Partial, Skipped: old.Skipped, NTFSRecords: map[string]map[uint64]model.NTFSName{}}
	rules := indexExcludeFile()
	for _, s := range old.Volumes {
		if ctx.Err() != nil {
			r.Canceled = true
			return r
		}
		records, ok := old.NTFSRecords[s.Root]
		if !ok {
			r.Volumes = append(r.Volumes, s)
			for _, v := range old.Entries {
				if model.Inside(s.Root, v.Path) && !model.IndexExcluded(v.Path, rules) && len(r.Entries) < 500000 {
					r.Entries = append(r.Entries, v)
				}
			}
			continue
		}
		updated, newStat, e := readNTFSChanges(ctx, s, records)
		if e != nil {
			r.Partial = true
			s.Partial = true
			s.Message = "Journal changed; rebuild this index"
			r.Volumes = append(r.Volumes, s)
			for _, v := range old.Entries {
				if model.Inside(s.Root, v.Path) && !model.IndexExcluded(v.Path, rules) && len(r.Entries) < 500000 {
					r.Entries = append(r.Entries, v)
				}
			}
			continue
		}
		r.NTFSRecords[s.Root] = updated
		base := len(r.Entries)
		idx := model.ResolveNTFSIndex(ctx, s.Root, updated, rules, min(max(10000, s.Indexed+10000), 500000-base), func(p model.IndexProgress) {
			if progress != nil {
				p.Indexed += base
				progress(p)
			}
		})
		if ctx.Err() != nil {
			r.Canceled = true
			return r
		}
		newStat.Indexed = len(idx.Entries)
		newStat.Skipped = idx.Skipped
		newStat.Partial = newStat.Partial || idx.Partial
		r.Volumes = append(r.Volumes, newStat)
		r.Partial = r.Partial || idx.Partial
		for _, v := range idx.Entries {
			if len(r.Entries) >= 500000 {
				r.Partial = true
				break
			}
			r.Entries = append(r.Entries, v)
		}
	}
	r.Finished = time.Now()
	return r
}
