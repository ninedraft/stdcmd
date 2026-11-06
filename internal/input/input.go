package input

import (
	"io"
	"os"
)

func Input(input string, stdin io.Reader) (io.ReadCloser, error) {
	if input == "" || input == "-" {
		return io.NopCloser(stdin), nil
	}

	return os.Open(input)
}
