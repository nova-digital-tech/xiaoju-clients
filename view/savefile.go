package view

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

// saveFile has the user choose where a file goes, in the save dialog of a
// desktop or the file picker of a phone, and waits for the answer: false when
// they canceled. Tests replace it.
var saveFile = func(name string, data []byte) (saved bool, err error) {
	cache, err := mygo.App.Path(mygo.PathCache)
	if err != nil {
		return false, err
	}
	dir, err := os.MkdirTemp(cache, "export-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "export")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return false, err
	}
	to, err := mygo.Dialog.SaveCopy(path, name)
	return to != "", err
}
