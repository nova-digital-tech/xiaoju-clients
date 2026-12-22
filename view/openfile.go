package view

import (
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"

	"github.com/nova-digital-tech/xiaoju-clients/core/record"
)

// openFile has the user choose a PGN file, in the open dialog of a desktop or
// the file picker of a phone, and waits for its name and what is in it, up to
// one byte more than record.Import takes. The name is "" when they canceled.
// Tests replace it.
var openFile = func() (name string, data []byte, err error) {
	var o mygo.OpenDialogOptions
	// Android knows files by a type their sender gives, often none for .pgn,
	// and would show those grey: there every file can be picked.
	if runtime.GOOS != "android" {
		o.Filters = []mygo.FileFilter{{Name: "PGN", Extensions: []string{"pgn"}}}
	}
	paths, err := mygo.Dialog.Open(o)
	if err != nil || len(paths) == 0 {
		return "", nil, err
	}
	if runtime.GOOS == "android" || runtime.GOOS == "ios" {
		defer os.Remove(paths[0]) // the picker's own copy
	}
	f, err := os.Open(paths[0])
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	data, err = io.ReadAll(io.LimitReader(f, record.MaxImport+1))
	return filepath.Base(paths[0]), data, err
}
