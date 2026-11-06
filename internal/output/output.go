package output

import (
	"io"
	"io/fs"
	"os"
)

func Output(name string, stdout io.Writer, perm fs.FileMode) (io.WriteCloser, error) {
	if name == "" || name == "-" {
		return nopCloser{Writer: stdout}, nil
	}

	return os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
}

type nopCloser struct {
	io.Writer
}

func (nopCloser) Close() error { return nil }
