//go:build ignore

// font_subset builds the packaged fonts in assets/fonts from the original
// fonts: 宋体 (Noto Serif SC, variable) and 楷体 (LXGW WenKai, Regular and
// Medium, renamed XJ Kai as its licence asks of a changed copy). They hold
// the characters of scripts.Charset: the three catalogs, the board's
// characters and printable ASCII. Run it again after a catalog changes;
// fonts_test.go fails until then.
//
// The originals (about 80 MB) are downloaded once into -src and checked
// against the checksums below. Run from the repository root:
//
//	go run scripts/font_subset.go [-src <dir>]
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/nova-digital-tech/xiaoju-clients/scripts"
)

const (
	wenkai = "https://github.com/lxgw/LxgwWenKai/releases/download/v1.530/"
	// The commit that added Noto Serif SC 2.003, pinned so the checksum holds.
	noto = "https://github.com/google/fonts/raw/2e61f4355afd22b801791b0df176065082423b87/ofl/notoserifsc/"
)

// The fonts made, from which original, at which address and checksum.
var fonts = []struct{ out, src, url, sum string }{
	{"NotoSerifSC-subset.ttf", "NotoSerifSC-wght.ttf", noto + "NotoSerifSC%5Bwght%5D.ttf",
		"050080d9255a86808f2945bffac582b31ef32bc36411ce29563b4961670c66f9"},
	{"XJKai-Regular-subset.ttf", "LXGWWenKai-Regular.ttf", wenkai + "LXGWWenKai-Regular.ttf",
		"2d73eea94ad808999d90c0000c239a84a33b09d4bc6ab6c5b8bbf1eda8a7fc8b"},
	{"XJKai-Medium-subset.ttf", "LXGWWenKai-Medium.ttf", wenkai + "LXGWWenKai-Medium.ttf",
		"f4b8a34d1f838fe411540cb7c97b1c384ac9738a876c4104500bc42508b2312a"},
}

// kaiNames is how LXGW WenKai's names become XJ Kai.
var kaiNames = []string{"LXGW WenKai", "XJ Kai", "LXGWWenKai", "XJKai", "霞鹜文楷", "XJ Kai", "霞鶩文楷", "XJ Kai"}

func main() {
	cache, _ := os.UserCacheDir()
	src := flag.String("src", filepath.Join(cache, "xiaoju-fonts"), "directory of the original fonts")
	flag.Parse()

	chars, err := scripts.Charset(".")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d characters\n", len(chars))
	for _, f := range fonts {
		data, err := original(filepath.Join(*src, f.src), f.url, f.sum)
		if err != nil {
			log.Fatal(err)
		}
		var rename []string
		if f.src != "NotoSerifSC-wght.ttf" {
			rename = kaiNames
		}
		out, missing, err := scripts.Subset(data, chars, rename...)
		if err != nil {
			log.Fatalf("%s: %v", f.src, err)
		}
		if len(missing) > 0 {
			log.Fatalf("%s has no glyph for %q", f.src, string(missing))
		}
		path := filepath.Join("assets", "fonts", f.out)
		if err := os.WriteFile(path, out, 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s  %d KB\n", path, len(out)/1024)
	}
}

// original reads the original font at path, downloading it from url first
// when it is not there, and checks it against sum.
func original(path, url, sum string) ([]byte, error) {
	if _, err := os.Stat(path); err != nil {
		fmt.Println("downloading", url)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
		resp, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("%s: %s", url, resp.Status)
		}
		tmp := path + ".part"
		f, err := os.Create(tmp)
		if err != nil {
			return nil, err
		}
		_, err = io.Copy(f, resp.Body)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return nil, err
		}
		if err := os.Rename(tmp, path); err != nil {
			return nil, err
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if h := sha256.Sum256(data); hex.EncodeToString(h[:]) != sum {
		return nil, fmt.Errorf("%s differs from the checksum in this script: delete it to download it again, or, if upstream changed, check the new version and update the checksum", path)
	}
	return data, nil
}
