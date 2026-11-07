package run

import (
	"cmp"
	"flag"
	"fmt"
	"os"
)

// SetUsage binds CLI-specific usage text to the standard flag package.
func SetUsage(message string) {
	flag.Usage = func() {
		_, _ = fmt.Fprintln(flag.CommandLine.Output(), message)
		hasFlags := false
		flag.VisitAll(func(*flag.Flag) { hasFlags = true })
		if hasFlags {
			_, _ = fmt.Fprintln(flag.CommandLine.Output(), "\nOptions:")
			flag.PrintDefaults()
		}
	}
}

func Main(fn func() (int, error)) {
	code, err := fn()
	if err != nil {
		code = cmp.Or(code, 1)

		_, _ = fmt.Fprintf(os.Stderr, "\nERROR: %v\n", err)
	}

	if code != 0 {
		os.Exit(code)
	}
}
