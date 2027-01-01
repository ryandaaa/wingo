package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestCompactFilesInspectorOwnsViewportAndScrollsActualChildren(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	dir := filepath.Join(root, "Documents", "WinGo")
	for _, scale := range []float64{1, 1.25, 1.5} {
		for _, dark := range []bool{false, true} {
			s := model.New(root)
			s.Surface = model.SurfaceWindow
			s.Window = "Files"
			s.Dark = dark
			s.Explorer.Jump(filepath.Join(root, "Documents"))
			s.Explorer.Go(dir)
			s.Explorer.Detail = true
			w, h := int(480*scale), int(346*scale)
			f := e.Render(s, w, h, scale)
			limit := -1
			for _, r := range f.Scrolls {
				if r.Path == "@files-detail" {
					limit = r.Limit
				}
			}
			if limit < 1 {
				t.Fatalf("folder inspector does not scroll (%d)", limit)
			}
			visited := map[string]bool{}
			for scroll := 0; scroll <= limit; scroll++ {
				s.FilesDetailScroll = scroll
				f = e.Render(s, w, h, scale)
				close := 0
				for _, hit := range f.Hits {
					if hit.Action == "detail" || hit.Action == "newfolder" || hit.Action == "sort" || strings.HasPrefix(hit.Action, "tab:") || strings.HasPrefix(hit.Action, "select:") {
						t.Fatalf("hidden file Hit %+v", hit)
					}
					if hit.Action == "detail:close" {
						close++
						if hit.Rect.Y != 8 || f.HitAt((hit.Rect.X+hit.Rect.W/2)*scale, (hit.Rect.Y+hit.Rect.H/2)*scale) != "detail:close" {
							t.Fatal("close moved or covered")
						}
					}
					if strings.HasPrefix(hit.Action, "inspector:child:") || hit.Action == "inspector:parent" || strings.HasPrefix(hit.Action, "inspector:copy:") {
						if hit.Rect.Y < 48 || hit.Rect.Bottom() > float64(h)/scale-18+.1 {
							t.Fatalf("unclipped target %+v", hit)
						}
						if f.HitAt((hit.Rect.X+hit.Rect.W/2)*scale, (hit.Rect.Y+hit.Rect.H/2)*scale) == hit.Action {
							visited[hit.Action] = true
						}
					}
				}
				if close != 1 {
					t.Fatalf("close count %d", close)
				}
			}
			rows, err := s.Explorer.InspectorChildren(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, v := range rows {
				if !v.Link && !visited["inspector:child:"+v.Path] {
					t.Fatalf("child unreachable after scroll: %s", v.Name)
				}
			}
			if !visited["inspector:parent"] || !visited["inspector:copy:"+dir] {
				t.Fatal("parent/copy inaccessible")
			}
			s.Act("detail:close")
			s.Motion.DetailReady = true
			s.Motion.DetailProgress = 1
			f = e.Render(s, w, h, scale)
			if s.FilesDetailScroll != 0 || hitCount(f, "detail") != 1 || hitCount(f, "detail:close") != 0 {
				t.Fatal("old compact inspector hit after close")
			}
		}
	}
}
func TestCompactFilesReadableLeafAndModifiedColumn(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(root)
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	dir := filepath.Join(root, "Documents", "WinGo", "Design")
	s.Explorer.Jump(filepath.Join(root, "Documents"))
	s.Explorer.Go(filepath.Dir(dir))
	s.Explorer.Go(dir)
	for _, scale := range []float64{1, 1.25, 1.5} {
		w, h := int(480*scale), int(346*scale)
		f := e.Render(s, w, h, scale)
		for _, hit := range f.Hits {
			if strings.HasPrefix(hit.Action, "select:") || strings.HasPrefix(hit.Action, "go:") {
				p := strings.SplitN(hit.Action, ":", 2)[1]
				if filepath.Dir(p) != dir {
					t.Fatalf("partial ancestor in compact columns: %+v", hit)
				}
				if hit.Rect.W < 200 {
					t.Fatalf("leaf row constrained: %+v", hit)
				}
			}
		}
	}
	s.Explorer.Jump(filepath.Join(root, "Documents"))
	s.Explorer.Tab().View = model.Details
	f := e.Render(s, 720, 520, 1.5)
	if hitCount(f, "sort:Name") != 1 || hitCount(f, "sort:Date modified") != 1 || hitCount(f, "sort:Type") != 0 || hitCount(f, "sort:Size") != 0 {
		t.Fatal("compact table lost separate readable modified column")
	}
}

func TestCompactHomeShowsAllPlacesAndScrollableRecent(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(root)
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	for _, rel := range []string{"Documents/Sprint notes.txt", "Downloads/Notes.txt", "Documents/README.md"} {
		path := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		s.RecordRecent(path, s.Now, info.Size(), true)
	}
	f := e.Render(s, 720, 520, 1.5)
	for _, name := range []string{"Desktop", "Downloads", "Documents", "Pictures", "Music", "Videos"} {
		if hitCount(f, "qa:jump:"+filepath.Join(root, name)) != 1 {
			t.Fatalf("%s not initially reachable", name)
		}
	}
	if hitCount(f, "newfolder") != 0 || hitCount(f, "sort") != 0 {
		t.Fatal("unusable folder toolbar on compact Home")
	}
	limit := -1
	for _, r := range f.Scrolls {
		if r.Path == "@files-home" {
			limit = r.Limit
		}
	}
	if limit < 1 {
		t.Fatal("Recent has no scroll")
	}
	s.Explorer.Tab().Current.Scroll = limit
	f = e.Render(s, 720, 520, 1.5)
	if hitCount(f, "recent:details:"+s.Recent[0]) != 1 {
		t.Fatal("featured recent unreachable")
	}
	for _, path := range s.Recent[1:] {
		if hitCount(f, s.RecentAction(path)) != 1 {
			t.Fatalf("recent row not reachable %s", path)
		}
	}
}

func TestHomeQueryRendersActualFilteredResultsAndClear(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(root)
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	p := filepath.Join(root, "Documents", "Sprint notes.txt")
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	s.RecordRecent(p, s.Now, info.Size(), true)
	s.Explorer.Tab().Query = "down"
	f := e.Render(s, 1000, 680, 1.25)
	if hitCount(f, "qa:jump:"+filepath.Join(root, "Downloads")) != 1 || hitCount(f, "qa:jump:"+filepath.Join(root, "Desktop")) != 0 || hitCount(f, "newfolder") != 0 || hitCount(f, "clear:file") != 1 {
		t.Fatal("incorrect Home places filter")
	}
	s.Explorer.Tab().Query = "sprint"
	f = e.Render(s, 1000, 680, 1.25)
	if hitCount(f, "recent:details:"+p) != 1 || hitCount(f, "qa:jump:"+filepath.Join(root, "Documents")) != 0 || hitCount(f, "clear:file") != 1 {
		t.Fatal("incorrect Home recent filter")
	}
	s.Explorer.Tab().Query = "nonexistent"
	f = e.Render(s, 1000, 680, 1.25)
	if hitCount(f, "clear:file") != 1 || hitCount(f, "recent:details:"+p) != 0 {
		t.Fatal("no-result clear unavailable")
	}
}
