package ui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Separate app-provided/user content from UI-authored copy: only literals are
// checked, and ordinary decimal points and selectable symbols remain intact.
func TestNoDecorativeDotSeparators(t *testing.T) {
	for _, root := range []string{".", "../model", "../native", "../../cmd/render"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			f, e := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if e != nil {
				return e
			}
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				v, e := strconv.Unquote(lit.Value)
				if e == nil && (strings.Contains(v, " · ") || strings.Contains(v, " • ")) {
					t.Errorf("decorative separator in %s: %q", path, v)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
