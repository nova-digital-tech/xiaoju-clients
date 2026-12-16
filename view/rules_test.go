package view

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The rules for the code of pages, components and skins: they do not read the
// platform, and take every colour from view/theme, the first two also from a
// skin.

const stylePkg = "github.com/egoist/mygo/style"

// colourFuncs are the functions of MyGo's style package that make a colour
// from numbers or a string.
var colourFuncs = map[string]bool{"Hex": true, "RGB": true, "RGBA": true, "P3": true, "Oklch": true}

var hexColour = regexp.MustCompile(`^#([0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

func platformReads(f *ast.File) (found []token.Pos) {
	return uses(f, "runtime", func(name string) bool { return name == "GOOS" })
}

func colourLiterals(f *ast.File) []token.Pos {
	found := uses(f, stylePkg, func(name string) bool { return colourFuncs[name] })
	// style.Color{…}, but not the type alone, which a component may take.
	isColour := map[token.Pos]bool{}
	for _, pos := range uses(f, stylePkg, func(name string) bool { return name == "Color" }) {
		isColour[pos] = true
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			if n.Type != nil && isColour[n.Type.Pos()] && len(n.Elts) > 0 {
				found = append(found, n.Pos())
			}
		case *ast.BasicLit:
			if v, err := strconv.Unquote(n.Value); n.Kind == token.STRING && err == nil && hexColour.MatchString(v) {
				found = append(found, n.Pos())
			}
		}
		return true
	})
	return found
}

// uses finds the names of package path that f uses and match accepts, under
// whatever name f imports the package. A dot import is found itself, since
// the names it brings in cannot be told apart.
func uses(f *ast.File, path string, match func(string) bool) (found []token.Pos) {
	for _, im := range f.Imports {
		if p, _ := strconv.Unquote(im.Path.Value); p != path {
			continue
		}
		local := path[strings.LastIndex(path, "/")+1:]
		if im.Name != nil {
			local = im.Name.Name
		}
		if local == "." {
			found = append(found, im.Pos())
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && match(sel.Sel.Name) {
				if x, ok := sel.X.(*ast.Ident); ok && x.Name == local {
					found = append(found, sel.Pos())
				}
			}
			return true
		})
	}
	return found
}

// violations applies rule to the Go files under view/page, view/component and
// view/skin in root, tests aside. A directory that does not exist yet has none.
func violations(t *testing.T, root string, rule func(*ast.File) []token.Pos) (found []string) {
	t.Helper()
	fset := token.NewFileSet()
	for _, dir := range []string{"page", "component", "skin"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			for _, pos := range rule(f) {
				found = append(found, fset.Position(pos).String())
			}
			return nil
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	return found
}

// checkRule applies rule to this repository, then to planted files: each of
// bad must be found, and good must not.
func checkRule(t *testing.T, rule func(*ast.File) []token.Pos, good string, bad ...string) {
	t.Helper()
	for _, at := range violations(t, ".", rule) {
		t.Errorf("violation at %s", at)
	}
	for i, src := range append([]string{good}, bad...) {
		for _, dir := range []string{"page", "component", "skin"} {
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, dir), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, dir, "planted.go"), []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := violations(t, root, rule); (len(got) > 0) != (i > 0) {
				t.Errorf("in view/%s: found %v in\n%s", dir, got, src)
			}
		}
	}
}

func TestNoPlatformReads(t *testing.T) {
	checkRule(t, platformReads,
		"package p\nimport \"runtime\"\nvar n = runtime.NumCPU()",
		"package p\nimport \"runtime\"\nvar x = runtime.GOOS == \"ios\"",
		"package p\nimport rt \"runtime\"\nvar x = rt.GOOS",
		"package p\nimport . \"runtime\"\nvar x = GOOS",
	)
}

func TestNoColourLiterals(t *testing.T) {
	checkRule(t, colourLiterals,
		"package p\nimport s \"github.com/egoist/mygo/style\"\nfunc f(c s.Color) { _ = s.TextColor(c); _ = s.Color{}; _ = \"#1\" }",
		"package p\nimport s \"github.com/egoist/mygo/style\"\nvar c = s.Hex(\"#233e3a\")",
		"package p\nimport s \"github.com/egoist/mygo/style\"\nvar c = s.RGB(1, 2, 3)",
		"package p\nimport \"github.com/egoist/mygo/style\"\nvar c = style.Color{R: 1, A: 255}",
		"package p\nconst c = \"#fff\"",
	)
}
