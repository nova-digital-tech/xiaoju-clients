// Package scripts holds development scripts; this test checks that spec/
// still matches the checksums sync_api.go recorded in api.sum.
//
// Run: go test ./scripts
package scripts

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPIChecksums(t *testing.T) {
	const fix = "copy it again: go run scripts/sync_api.go -ref <version>"

	f, err := os.Open("api.sum")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	want := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		sum, name, ok := strings.Cut(line, "  ")
		if !ok {
			t.Fatalf("api.sum: malformed line %q", line)
		}
		want[name] = sum
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if len(want) == 0 {
		t.Fatal("api.sum lists no files")
	}

	root := filepath.Join("..", "spec")
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum, ok := want[rel]
		switch {
		case !ok:
			t.Errorf("spec/%s is not in api.sum; %s", rel, fix)
		case sum != fmt.Sprintf("%x", sha256.Sum256(data)):
			t.Errorf("spec/%s differs from the copied version; %s", rel, fix)
		}
		delete(want, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range want {
		t.Errorf("spec/%s is missing; %s", name, fix)
	}
}
