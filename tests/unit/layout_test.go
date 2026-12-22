package unit

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// layerImports are the imports that tie a file to a layer: storage, HTTP,
// markup or migrations. Other imports (the standard library, apperr,
// validate, ...) are free for every role.
var layerImports = []string{
	"database/sql",
	"embed",
	"net/http",
	"github.com/a-h/templ",
	"hypermedia/pkg/migrate",
	"hypermedia/pkg/sqlite",
	"hypermedia/pkg/ui",
	"hypermedia/pkg/web",
}

// roles are a feature module's file roles (doc/layout.md) and the layer
// imports each may use. A file is named after its role, or <role>_<topic>
// once a role is split.
var roles = map[string][]string{
	"model":   nil,
	"const":   nil,
	"msg":     nil,
	"errors":  nil,
	"service": {"hypermedia/pkg/sqlite"},
	"repo":    {"database/sql", "hypermedia/pkg/sqlite"},
	"migrate": {"embed", "hypermedia/pkg/migrate"},
	"http":    {"net/http", "hypermedia/pkg/web"},
	"ui":      {"github.com/a-h/templ", "hypermedia/pkg/ui", "hypermedia/pkg/web"},
}

func TestModulesFollowTheFileRoles(t *testing.T) {
	modules, err := filepath.Glob("../../pkg/*/service.go")
	if err != nil {
		t.Fatal(err)
	}

	if len(modules) == 0 {
		t.Fatal("no feature modules found")
	}

	for _, svc := range modules {
		dir := filepath.Dir(svc)

		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}

		for _, e := range entries {
			if e.IsDir() {
				continue
			}

			checkRoleFile(t, filepath.Join(dir, e.Name()))
		}
	}
}

func checkRoleFile(t *testing.T, path string) {
	t.Helper()

	name := filepath.Base(path)
	if name == "README.md" {
		return
	}

	base, ok := strings.CutSuffix(name, "_templ.go")
	if !ok {
		base, ok = strings.CutSuffix(name, ".go")
	}

	if !ok {
		base, ok = strings.CutSuffix(name, ".templ")
	}

	if !ok {
		t.Errorf("%s: not a Go or templ file", path)

		return
	}

	role, _, _ := strings.Cut(base, "_")

	allowed, known := roles[role]
	if !known {
		t.Errorf("%s: %q is not a file role (doc/layout.md)", path, role)

		return
	}

	if !strings.HasSuffix(name, ".go") {
		return // .templ sources are checked through their generated _templ.go
	}

	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}

	for _, imp := range f.Imports {
		p, _ := strconv.Unquote(imp.Path.Value)
		if layer := layerOf(p); layer != "" && !slices.Contains(allowed, layer) {
			t.Errorf("%s: a %s file may not import %s", path, role, p)
		}
	}
}

func layerOf(p string) string {
	for _, l := range layerImports {
		if p == l || strings.HasPrefix(p, l+"/") {
			return l
		}
	}

	return ""
}

// TestErrorValuesLiveInErrorsGo checks every package: package-level error
// values (errors.New, fmt.Errorf, apperr.*) are declared in errors.go.
func TestErrorValuesLiveInErrorsGo(t *testing.T) {
	var files []string
	for _, pattern := range []string{"../../pkg/*/*.go", "../../pkg/*/*/*.go", "../../cmd/*/*.go"} {
		found, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}

		files = append(files, found...)
	}

	for _, path := range files {
		if filepath.Base(path) == "errors.go" || strings.HasSuffix(path, "_templ.go") {
			continue
		}

		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}

		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}

			for _, spec := range gd.Specs {
				for i, v := range spec.(*ast.ValueSpec).Values {
					if isErrorValue(v) {
						t.Errorf("%s: %s belongs in errors.go", path, spec.(*ast.ValueSpec).Names[i].Name)
					}
				}
			}
		}
	}
}

func isErrorValue(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}

	switch pkg.Name {
	case "apperr":
		return true
	case "errors":
		return sel.Sel.Name == "New"
	case "fmt":
		return sel.Sel.Name == "Errorf"
	}

	return false
}
