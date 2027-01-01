package model

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Entry struct {
	Path, Name      string
	Dir             bool
	Link, InfoKnown bool
	Size            int64
	Modified        time.Time
}
type View string

const (
	Columns View = "Columns"
	Details View = "Details"
	Grid    View = "Grid"
	List    View = "List"
)

type Location struct {
	Path     string
	Selected string
	Scroll   int
}
type Snapshot struct {
	Special string
	View    View
	Current Location
	Trail   []Location
	Query   string
	Multi   []string
	Anchor  string
}

func (t *Tab) snapshot() Snapshot {
	return Snapshot{t.Special, t.View, t.Current, append([]Location(nil), t.Trail...), t.Query, append([]string(nil), t.Multi...), t.Anchor}
}
func (t *Tab) restore(s Snapshot) {
	t.Special = s.Special
	t.View = s.View
	t.Current = s.Current
	t.Trail = append([]Location(nil), s.Trail...)
	t.Query = s.Query
	t.Multi = append([]string(nil), s.Multi...)
	t.Anchor = s.Anchor
}

type Tab struct {
	Special       string
	Multi         []string
	Anchor        string
	Current       Location
	Back, Forward []Snapshot
	Trail         []Location
	Query         string
	View          View
	SortColumn    string
	Descending    bool
	MixedSorting  bool
}
type Explorer struct {
	BatchClipboard      []string
	UndoGroups          []int
	Async               bool
	Listing             ListingState
	ReadOnly            bool
	LiveEdit            bool
	LiveUndoAvailable   bool
	LiveRedoAvailable   bool
	FindLocked          bool
	Clipboard           FileClipboard
	Undo                []FileMove
	Recycled            map[string]string
	Tabs                []Tab
	closedTabs          []ClosedTab
	tabRailOffset       int
	typeahead           fileTypeahead
	Active              int
	Root                string
	Detail              bool
	columnInspectorPath string
	columnInspectorTab  int
	Thumbnails          ThumbnailCache
	TypeIcons           TypeIconCache
	sorted              map[listingViewKey][]Entry
	sortedOrder         []listingViewKey
	namespaces          map[string]NamespaceListing
	namespaceRev        uint64
	namespaceView       namespaceViewKey
	namespaceRows       []NamespaceItem
}

func NewExplorer(root string) Explorer {
	return Explorer{Root: root, Tabs: []Tab{{Current: Location{Path: ""}, View: Columns}}}
}
func (e *Explorer) Tab() *Tab        { return &e.Tabs[e.Active] }
func (e *Explorer) Jump(path string) { e.navigate(path, true) }
func (e *Explorer) Go(path string)   { e.navigate(path, false) }
func (e *Explorer) navigate(path string, reset bool) {
	e.columnInspectorPath = ""
	e.ResetTypeahead()
	t := e.Tab()
	if path != "" {
		path = filepath.Clean(path)
	}
	if path == t.Current.Path && !reset && t.Special == "" {
		return
	}
	t.Back = append(t.Back, t.snapshot())
	t.Forward = nil
	t.Special = ""
	old := append([]Location(nil), t.Trail...)
	for i := range old {
		if old[i].Path == t.Current.Path {
			old[i] = t.Current
		}
	}
	t.Current = Location{Path: path}
	t.Multi = nil
	t.Anchor = ""
	t.Query = ""
	if path == "" {
		t.Trail = nil
		return
	}
	if reset {
		t.Trail = []Location{{Path: path}}
		return
	}
	anchor := e.Root
	if len(old) > 0 && Inside(old[0].Path, path) {
		anchor = old[0].Path
	}
	trail := []Location{}
	for p := path; ; p = filepath.Dir(p) {
		trail = append(trail, Location{Path: p})
		if p == anchor || filepath.Dir(p) == p {
			break
		}
	}
	for i, j := 0, len(trail)-1; i < j; i, j = i+1, j-1 {
		trail[i], trail[j] = trail[j], trail[i]
	}
	for i := range trail {
		for _, prev := range old {
			if trail[i].Path == prev.Path {
				trail[i] = prev
				break
			}
		}
	}
	for i := 0; i+1 < len(trail); i++ {
		trail[i].Selected = trail[i+1].Path
	}
	t.Trail = trail
	t.Current = trail[len(trail)-1]
}
func (e *Explorer) Back() {
	e.columnInspectorPath = ""
	e.ResetTypeahead()
	t := e.Tab()
	if n := len(t.Back); n > 0 {
		v := t.Back[n-1]
		t.Back = t.Back[:n-1]
		t.Forward = append(t.Forward, t.snapshot())
		t.restore(v)
	}
}
func (e *Explorer) Forward() {
	e.columnInspectorPath = ""
	e.ResetTypeahead()
	t := e.Tab()
	if n := len(t.Forward); n > 0 {
		v := t.Forward[n-1]
		t.Forward = t.Forward[:n-1]
		t.Back = append(t.Back, t.snapshot())
		t.restore(v)
	}
}
func (e *Explorer) Up() {
	if key := e.NamespaceKey(); key != "" {
		if PortableNamespaceKey(key) && key != PortableNamespace {
			parent := e.NamespaceListing().ParentKey
			if !PortableNamespaceKey(parent) || parent == key {
				parent = PortableNamespace
			}
			e.ShowNamespace(parent)
		} else if strings.HasPrefix(key, NetworkServerPrefix) {
			e.ShowNamespace(NetworkNamespace)
		} else {
			e.ShowDrives()
		}
		return
	}
	p := e.Tab().Current.Path
	if p == "" {
		return
	}
	if p == e.Root {
		e.Jump("")
		return
	}
	e.Go(filepath.Dir(p))
}
func (e *Explorer) Scroll(path string, delta, limit int) {
	t := e.Tab()
	adj := func(l *Location) { l.Scroll = max(0, min(limit, l.Scroll+delta)) }
	if t.Current.Path == path {
		adj(&t.Current)
	}
	for i := range t.Trail {
		if t.Trail[i].Path == path {
			if t.Current.Path == path {
				t.Trail[i].Scroll = t.Current.Scroll
			} else {
				adj(&t.Trail[i])
			}
			break
		}
	}
}
func (e *Explorer) StepSelection(delta int) string { return e.StepSelectionVisible(delta, 10) }
func (e *Explorer) StepSelectionVisible(delta, visible int) string {
	e.ResetTypeahead()
	if e.FindLocked {
		return ""
	}
	t := e.Tab()
	entries, err := e.Read(t.Current.Path, t.Query)
	if err != nil || len(entries) == 0 {
		return ""
	}
	i := -1
	for j, v := range entries {
		if v.Path == t.Current.Selected {
			i = j
			break
		}
	}
	if i < 0 {
		i = 0
	} else {
		i = max(0, min(len(entries)-1, i+delta))
	}
	return e.selectFileRow(entries, i, visible)
}
func (e *Explorer) SelectBoundary(end bool, visible int) string {
	e.ResetTypeahead()
	if e.FindLocked {
		return ""
	}
	t := e.Tab()
	entries, err := e.Read(t.Current.Path, t.Query)
	if err != nil || len(entries) == 0 {
		return ""
	}
	i := 0
	if end {
		i = len(entries) - 1
	}
	return e.selectFileRow(entries, i, visible)
}
func (e *Explorer) selectFileRow(entries []Entry, i, visible int) string {
	t := e.Tab()
	e.Select(entries[i].Path)
	visible = max(1, visible)
	if i < t.Current.Scroll {
		t.Current.Scroll = i
	} else if i >= t.Current.Scroll+visible {
		t.Current.Scroll = i - visible + 1
	}
	t.Current.Scroll = max(0, min(max(0, len(entries)-visible), t.Current.Scroll))
	return t.Current.Selected
}
func (e *Explorer) NewTab() {
	e.revealTab()
	e.columnInspectorPath = ""
	e.ResetTypeahead()
	if len(e.Tabs) >= 128 {
		return
	}
	t := e.Tab()
	e.Tabs = append(e.Tabs, Tab{View: t.View, SortColumn: t.SortColumn, Descending: t.Descending, MixedSorting: t.MixedSorting})
	e.Active = len(e.Tabs) - 1
}
func (e *Explorer) CloseTab(i int) {
	e.revealTab()
	e.columnInspectorPath = ""
	e.ResetTypeahead()
	if i < 0 || i >= len(e.Tabs) {
		return
	}
	e.rememberClosed(i)
	if len(e.Tabs) == 1 {
		e.Tabs[0] = Tab{View: Columns}
		return
	}
	e.Tabs = append(e.Tabs[:i], e.Tabs[i+1:]...)
	if i < e.Active {
		e.Active--
	}
	e.Active = min(e.Active, len(e.Tabs)-1)
}
func (e *Explorer) SelectTab(i int) {
	e.revealTab()
	e.columnInspectorPath = ""
	e.ResetTypeahead()
	if i >= 0 && i < len(e.Tabs) {
		e.Active = i
	}
}
func (e *Explorer) Select(p string) {
	if e.FindLocked {
		return
	}
	t := e.Tab()
	// File jobs (such as paste/undo) may return a newly created path. A
	// filtered list must never silently select an item it does not show.
	if p != "" && !t.matchesSelectionFilter(p) {
		p = ""
	}
	t.Current.Selected = p
	t.Multi = nil
	t.Anchor = p
}
func (t *Tab) matchesSelectionFilter(p string) bool {
	if t.Query == "" || t.Current.Path == "" || (t.Special != "" && t.Special != "Gallery") {
		return true
	}
	return filepath.Dir(p) == t.Current.Path && strings.Contains(strings.ToLower(filepath.Base(p)), strings.ToLower(t.Query))
}
func (e *Explorer) DisplayName() string {
	if name := NamespaceTitle(e.Tab().Special); name != "" {
		if PortableNamespaceKey(e.Tab().Special) {
			if title := e.NamespaceListing().Title; title != "" {
				return title
			}
		}
		return name
	}
	if e.Tab().Special == "Gallery" {
		return "Gallery"
	}
	if e.Tab().Special == "Drives" {
		return "This PC"
	}
	p := e.Tab().Current.Path
	if p == "" {
		return "Home"
	}
	return filepath.Base(p)
}
func (e *Explorer) NewFolder(name string) error {
	if e.ReadOnly {
		return fmt.Errorf("read-only preview")
	}
	if !validName(name) {
		return fmt.Errorf("invalid folder name")
	}
	path := e.Tab().Current.Path
	if path == "" {
		return fmt.Errorf("open a folder first")
	}
	if !Inside(e.Root, path) {
		return fmt.Errorf("outside preview workspace")
	}
	// Reject symlink escapes when writing.
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(e.Root)
	if err != nil {
		return err
	}
	if !Inside(root, real) || !SamePathSpelling(e.Root, root) || !SamePathSpelling(path, real) {
		return fmt.Errorf("outside preview workspace or linked folder")
	}
	return os.Mkdir(filepath.Join(real, name), 0700)
}
func Inside(root, path string) bool {
	r, err := filepath.Rel(root, path)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

func (e *Explorer) NavigateAddress(input string) error {
	p := strings.TrimSpace(input)
	if e.ReadOnly {
		switch strings.ToLower(p) {
		case "network", "shell:networkplacesfolder", "::{f02c1a0d-be21-4350-88b0-7367fc96ef3c}":
			e.ShowNamespace(NetworkNamespace)
			return nil
		case "recycle bin", "shell:recyclebinfolder":
			e.ShowNamespace(RecycleNamespace)
			return nil
		}
		if server, ok := UNCServer(p); ok {
			e.ShowNamespace(NetworkServerPrefix + server)
			return nil
		}
	}
	if p == "" {
		return fmt.Errorf("enter a folder path")
	}
	if !filepath.IsAbs(p) {
		base := e.Tab().Current.Path
		if base == "" {
			base = e.Root
		}
		p = filepath.Join(base, p)
	}
	p = filepath.Clean(p)
	if !Inside(e.Root, p) {
		return fmt.Errorf("outside selected folder; open another read-only window to browse there")
	}
	root, err := filepath.EvalSymlinks(e.Root)
	if err != nil {
		return err
	}
	actual, err := filepath.EvalSymlinks(p)
	if err != nil {
		return err
	}
	if !Inside(root, actual) {
		return fmt.Errorf("folder resolves outside the selected folder")
	}
	info, err := os.Stat(actual)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("address is not a folder")
	}
	e.Go(p)
	return nil
}
