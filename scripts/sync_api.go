//go:build ignore

// sync_api copies the spec directory of the xiaoju repository at a given
// version (tag or commit) into this repository's spec/ and records the
// checksums in scripts/api.sum, which api_test.go checks.
//
// Run from the repository root:
//
//	go run scripts/sync_api.go -ref <tag-or-commit> [-repo <url-or-path>]
package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	ref := flag.String("ref", "", "tag or commit of the xiaoju repository (required)")
	repo := flag.String("repo", "https://github.com/nova-digital-tech/xiaoju.git", "xiaoju repository URL or local path")
	flag.Parse()
	if *ref == "" {
		flag.Usage()
		os.Exit(2)
	}
	if _, err := os.Stat("go.mod"); err != nil {
		log.Fatal("run from the repository root")
	}

	tmp, err := os.MkdirTemp("", "sync_api")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(tmp)
	bare := filepath.Join(tmp, "xiaoju.git")
	git("", "clone", "--quiet", "--bare", "--filter=blob:none", *repo, bare)
	commit := strings.TrimSpace(git(bare, "rev-parse", "--verify", *ref+"^{commit}"))

	names := strings.Fields(git(bare, "ls-tree", "-r", "--name-only", commit, "spec"))
	if len(names) == 0 {
		log.Fatalf("no spec directory at %s", commit)
	}
	// Read everything before touching spec/, so a failure leaves it as it was.
	files := map[string]string{}
	for _, n := range names {
		files[strings.TrimPrefix(n, "spec/")] = git(bare, "show", commit+":"+n)
	}

	if err := os.RemoveAll("spec"); err != nil {
		log.Fatal(err)
	}
	sum := fmt.Sprintf("# xiaoju %s %s\n", *ref, commit)
	for _, n := range names {
		rel := strings.TrimPrefix(n, "spec/")
		dst := filepath.Join("spec", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(files[rel]), 0o644); err != nil {
			log.Fatal(err)
		}
		sum += fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(files[rel])), rel)
	}
	if err := os.WriteFile(filepath.Join("scripts", "api.sum"), []byte(sum), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("copied %d files from xiaoju %s (%s)\n", len(names), *ref, commit)
}

// git runs git in dir and returns its stdout; it exits on failure.
func git(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		log.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
	return string(out)
}
