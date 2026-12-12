package core

import (
	"os/exec"
	"strings"
	"testing"
)

const module = "github.com/nova-digital-tech/xiaoju-clients"

func under(pkg, dir string) bool { return pkg == dir || strings.HasPrefix(pkg, dir+"/") }

// TestDependencies enforces the import rules of the client doc §8: no package
// under core/, engine/ or platform/ (except platform/native) imports MyGo,
// directly or not, nor any package that §8 forbids it.
func TestDependencies(t *testing.T) {
	// One line per package: its path, then every package it depends on.
	out, err := exec.Command("go", "list", "-e",
		"-f", `{{.ImportPath}}{{range .Deps}} {{.}}{{end}}`,
		module+"/core/...", module+"/engine/...", module+"/platform/...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	mygo, native, view := "github.com/egoist/mygo", module+"/platform/native", module+"/view"
	checked := 0
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || under(f[0], native) {
			continue
		}
		forbidden := []string{mygo, native, view}
		if under(f[0], module+"/platform") {
			forbidden = append(forbidden, module+"/core")
		}
		checked++
		for _, dep := range f[1:] {
			for _, x := range forbidden {
				if under(dep, x) {
					t.Errorf("%s imports %s", f[0], dep)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("go list listed no packages")
	}
}
