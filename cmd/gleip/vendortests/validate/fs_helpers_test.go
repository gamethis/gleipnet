package validatetest

import (
	"errors"
	"io/fs"
	"testing/fstest"
)

// missingDir fails every Open, so ReadDir fails.
type missingDir struct{}

func (missingDir) Open(string) (fs.File, error) { return nil, errors.New("no such directory") }

// unreadableFile lists one profile but fails to open it.
type unreadableFile struct{}

func (unreadableFile) Open(name string) (fs.File, error) {
	if name == "." {
		return fstest.MapFS{"x.yaml": {Data: []byte("x")}}.Open(".")
	}
	return nil, errors.New("permission denied")
}
