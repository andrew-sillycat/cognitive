package contracts_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Guard literal SQL in production sources, including scripts. This is not a
// substitute for database privileges or draining older writers at deployment.
func TestCaseStateWriteBoundary(t *testing.T) {
	root := os.DirFS("../..")
	writes := regexp.MustCompile(`(?i)\b(insert\s+into|update|delete\s+from|truncate(?:\s+table)?)\s+(?:"?\w+"?\.)?"?(op_dd_case|op_state_event)\b`)
	allowed := map[string]map[string]int{
		"ontology/operational/store.go":      {"InsertCase": 1, "changeCase": 2, "AssignCaseReviewerAtomic": 1},
		"ontology/operational/case_event.go": {"appendEvent": 1},
	}
	err := fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", "dist", "vendor", "bin", ".git", ".cache":
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		switch filepath.Ext(path) {
		case ".go", ".sql", ".sh", ".py", ".ts", ".js", ".mjs":
		default:
			return nil
		}
		src, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		if !writes.Match(src) {
			return nil
		}
		if allowed[path] == nil {
			t.Errorf("unexpected case SQL in %s", path)
			return nil
		}
		files := token.NewFileSet()
		f, err := parser.ParseFile(files, path, src, 0)
		if err != nil {
			return err
		}
		for _, loc := range writes.FindAllIndex(src, -1) {
			name := ""
			for _, decl := range f.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && files.Position(fn.Pos()).Offset <= loc[0] && files.Position(fn.End()).Offset > loc[0] {
					name = fn.Name.Name
					break
				}
			}
			allowed[path][name]--
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for path, counts := range allowed {
		for name, delta := range counts {
			if delta != 0 {
				t.Errorf("review changed case writes in %s:%s (difference %d)", path, name, -delta)
			}
		}
	}
}
