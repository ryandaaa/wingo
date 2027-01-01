//go:build windows

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows/registry"
	"io"
	"strings"
	"time"
)

func registryRoot(hive string) (registry.Key, error) {
	switch hive {
	case "HKCU":
		return registry.CURRENT_USER, nil
	case "HKLM":
		return registry.LOCAL_MACHINE, nil
	case "HKCR":
		return registry.CLASSES_ROOT, nil
	case "HKU":
		return registry.USERS, nil
	case "HKCC":
		return registry.CURRENT_CONFIG, nil
	}
	return 0, errors.New("Registry hive unavailable")
}
func openRegistryRead(key string) (registry.Key, error) {
	loc, e := model.ParseRegistryLocation(key)
	if e != nil {
		return 0, e
	}
	root, e := registryRoot(loc.Hive)
	if e != nil {
		return 0, e
	}
	// No write/elevation, no remote registry connection, no explicit expansion.
	return registry.OpenKey(root, strings.Join(loc.Parts, "\\"), registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
}
func readRegistrySnapshot(path string, progress func(int)) model.RegistrySnapshot {
	out := model.RegistrySnapshot{Key: path}
	k, e := openRegistryRead(path)
	if e != nil {
		out.Error = e.Error()
		return out
	}
	defer k.Close()
	info, e := k.Stat()
	if e != nil {
		out.Error = e.Error()
		return out
	}
	list, e := k.ReadSubKeyNames(model.RegistryListLimit)
	if e != nil && e != io.EOF {
		out.Partial = true
	}
	for _, v := range list {
		if model.RegistryChildName(v) {
			out.Children = append(out.Children, v)
		}
	}
	if int(info.SubKeyCount) > model.RegistryListLimit {
		out.Partial = true
	}
	// x/sys preallocates the full ValueCount in ReadValueNames. Refuse very
	// large allocations instead of risking memory pressure for a key listing.
	if info.ValueCount > 10000 {
		out.Partial = true
		return out
	}
	names, e := k.ReadValueNames(model.RegistryListLimit)
	if e != nil && e != io.EOF {
		out.Partial = true
	}
	if int(info.ValueCount) > model.RegistryListLimit {
		out.Partial = true
	}
	last := time.Time{}
	for _, name := range names {
		if len(name) > 16383 || strings.ContainsRune(name, 0) {
			out.Partial = true
			continue
		}
		size, kind, e := k.GetValue(name, nil)
		v := model.RegistryValueMeta{ID: model.RegistryValueID(path, name), Name: name, Kind: kind, Size: size, Known: e == nil && size >= 0}
		if !v.Known {
			out.Partial = true
		}
		out.Values = append(out.Values, v)
		if progress != nil && time.Since(last) >= 100*time.Millisecond {
			progress(len(out.Children) + len(out.Values))
			last = time.Now()
		}
	}
	return out
}
func readRegistryValue(key string, expected model.RegistryValueMeta) model.RegistryValueDetail {
	d := model.RegistryValueDetail{Key: key, Meta: expected}
	k, e := openRegistryRead(key)
	if e != nil {
		d.Error = e.Error()
		return d
	}
	defer k.Close()
	size, kind, e := k.GetValue(expected.Name, nil)
	if e != nil || size != expected.Size || kind != expected.Kind {
		d.Error = "Value changed; refresh the key"
		return d
	}
	if size > model.RegistryValueLimit {
		d.Error = "Value is larger than the 64 KiB read limit"
		return d
	}
	b := make([]byte, size)
	n, kind, e := k.GetValue(expected.Name, b)
	if e != nil || n != size || kind != expected.Kind {
		d.Error = "Value changed while reading; refresh the key"
		return d
	}
	d, e = model.DecodeRegistryValue(expected, key, b)
	if e != nil {
		d.Error = e.Error()
	}
	return d
}

type registryJobResult struct {
	Snapshot *model.RegistrySnapshot
	Detail   *model.RegistryValueDetail
}

func (h *host) requestRegistry() {
	s := &h.state.Registry
	s.Init()
	if h.registryBusy || h.smoke != nil {
		return
	}
	key := s.Key
	s.Loading = true
	s.Progress = 0
	h.registryProgress.Store(nil)
	h.registryBusy = true
	if h.registryResults == nil {
		h.registryResults = make(chan registryJobResult, 1)
	}
	ch, hwnd := h.registryResults, h.hwnd
	go func() {
		v := readRegistrySnapshot(key, func(n int) {
			h.registryProgress.Store(&readingProgress{Key: key, Count: n})
			pPostMessage.Call(hwnd, 0x8057, 0, 0)
		})
		ch <- registryJobResult{Snapshot: &v}
		pPostMessage.Call(hwnd, 0x8058, 0, 0)
	}()
}
func (h *host) requestRegistryValue() {
	s := &h.state.Registry
	if h.registryBusy || h.smoke != nil {
		return
	}
	v, ok := s.SelectedValue()
	if !ok {
		return
	}
	key := s.Key
	s.DetailLoading = true
	h.registryBusy = true
	if h.registryResults == nil {
		h.registryResults = make(chan registryJobResult, 1)
	}
	ch, hwnd := h.registryResults, h.hwnd
	go func() {
		d := readRegistryValue(key, v)
		ch <- registryJobResult{Detail: &d}
		pPostMessage.Call(hwnd, 0x8058, 0, 0)
	}()
}
func (h *host) finishRegistryJob() {
	select {
	case v := <-h.registryResults:
		h.registryBusy = false
		s := &h.state.Registry
		if v.Snapshot != nil {
			if !s.Apply(*v.Snapshot) {
				h.requestRegistry()
				return
			}
			if s.Selected != "" {
				h.requestRegistryValue()
			}
		}
		if v.Detail != nil {
			if s.Loading {
				h.requestRegistry()
				return
			}
			if !s.ApplyDetail(*v.Detail) && s.Selected != "" {
				h.requestRegistryValue()
			}
		}
	default:
	}
}
func (h *host) registryAction(a string) bool {
	if h.state.Window != "Registry" || !strings.HasPrefix(a, "registry:") {
		return false
	}
	s := &h.state.Registry
	navigate := func(key string) {
		if s.Navigate(key) {
			h.requestRegistry()
		}
		h.state.Focus = ""
	}
	switch a {
	case "registry:go":
		navigate(s.Address)
	case "registry:back":
		if s.NavigateBack() {
			h.requestRegistry()
		}
	case "registry:forward":
		if s.NavigateForward() {
			h.requestRegistry()
		}
	case "registry:up":
		if loc, e := model.ParseRegistryLocation(s.Key); e == nil {
			navigate(loc.Parent().String())
		}
	case "registry:clear-search":
		s.Query = ""
		s.KeyScroll = 0
		s.ValueScroll = 0
		h.state.SetFocus("registry-search")
	case "registry:refresh":
		s.Loading = true
		h.requestRegistry()
	case "registry:close-detail":
		s.Selected = ""
		s.Detail = model.RegistryValueDetail{}
	case "registry:copy":
		if v, ok := s.SelectedValue(); ok && s.Detail.Meta.ID == v.ID && s.Detail.Error == "" && s.Detail.Key == s.Key {
			if e := writeClipboard(h.hwnd, s.Detail.CopyText); e != nil {
				s.Status = e.Error()
			} else {
				s.Status = "Registry value copied"
			}
		}
	case "registry:windows":
		if e := shellOpen("regedit.exe", h.hwnd); e != nil {
			s.Status = e.Error()
		}
	default:
		if hive, ok := strings.CutPrefix(a, "registry:hive:"); ok {
			for _, v := range model.RegistryHives {
				if v == hive {
					navigate(v)
					break
				}
			}
		}
		if name, ok := strings.CutPrefix(a, "registry:child:"); ok {
			for _, v := range s.Snapshot.Children {
				if v == name {
					if loc, e := model.ParseRegistryLocation(s.Key); e == nil {
						if p, ok := loc.Child(v); ok {
							navigate(p.String())
						}
					}
					break
				}
			}
		}
		if key, ok := strings.CutPrefix(a, "registry:crumb:"); ok {
			cur, e := model.ParseRegistryLocation(s.Key)
			if e == nil {
				for {
					if cur.String() == key {
						navigate(key)
						break
					}
					if len(cur.Parts) == 0 {
						break
					}
					cur = cur.Parent()
				}
			}
		}
		if id, ok := strings.CutPrefix(a, "registry:value:"); ok {
			for _, v := range s.Values() {
				if v.ID == id && v.Known {
					s.Selected = id
					s.Detail = model.RegistryValueDetail{}
					s.DetailLoading = true
					s.DetailScroll = 0
					h.requestRegistryValue()
					break
				}
			}
		}
	}
	return true
}
