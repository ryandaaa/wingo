//go:build windows && amd64

package native

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

func TestRunCompletionNativeDirectory(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"alpha", "Alps docs", "unrelated"} {
		if e := os.Mkdir(filepath.Join(root, name), 0700); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.WriteFile(filepath.Join(root, "alpine.txt"), []byte("fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	result := collectRunCompletions(runCompletionRequest{input: filepath.Join(root, "al"), revision: 4, direction: 1})
	if result.status != "" || result.limited || len(result.paths) != 3 {
		t.Fatalf("native directory completion: %+v", result)
	}
	want := []string{
		filepath.Join(root, "alpha") + `\`,
		filepath.Join(root, "alpine.txt"),
		filepath.Join(root, "Alps docs") + `\`,
	}
	for i, s := range want {
		if strings.Contains(s, " ") {
			s = "\"" + s + "\""
		}
		if result.paths[i] != s {
			t.Fatalf("candidate %d: %q != %q", i, result.paths[i], s)
		}
	}
	for _, bad := range []string{`\\server\share\x`, `C:relative`, "notepad --argument"} {
		got := collectRunCompletions(runCompletionRequest{input: bad})
		if len(got.paths) != 0 || got.status == "" {
			t.Fatal("nonlocal/not-a-path completion accepted", bad)
		}
	}
}
func TestRunCompletionStaleNativeResult(t *testing.T) {
	s := model.New(t.TempDir())
	s.Panel = "Run"
	s.SetFocus("run")
	s.ReplaceText(`C:\Us`)
	req := runCompletionRequest{s.RunInput, s.RunRevision, 1}
	h := &host{state: s, runCompletionPending: &req, runCompletionBusy: true, runCompletionResults: make(chan runCompletionResult, 1)}
	s.ReplaceText("x")
	s.Erase() // identical text, different edit revision
	h.runCompletionResults <- runCompletionResult{request: req, paths: []string{`C:\Users\`}}
	h.finishRunCompletion()
	if s.RunInput != req.input || h.runCompletionPending != nil || h.runCompletionBusy {
		t.Fatal("stale worker overwrote fresh input")
	}
	// A current, matching result can populate the cycle and then reverse.
	req = runCompletionRequest{s.RunInput, s.RunRevision, 1}
	h.runCompletionPending = &req
	h.runCompletionResults <- runCompletionResult{request: req, paths: []string{`C:\Users\`, `C:\UserData\`}}
	h.finishRunCompletion()
	if s.RunInput != `C:\UserData\` {
		t.Fatal("current candidate missing", s.RunInput)
	}
	h.runComplete(-1)
	if s.RunInput != `C:\Users\` {
		t.Fatal("reverse cycle not applied", s.RunInput)
	}
}
