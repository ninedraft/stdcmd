package run

import (
	"cmp"
	"fmt"
	"os"
)

func Main(fn func() (int, error)) {
	code, err := fn()
	if err != nil {
		code = cmp.Or(code, 1)

		fmt.Fprintf(os.Stderr, "\nERROR: %v\n", err)
	}

	if code != 0 {
		os.Exit(code)
	}
}
