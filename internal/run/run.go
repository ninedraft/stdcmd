package run

import (
	"cmp"
	"flag"
	"fmt"
	"os"
)

// SetUsage binds CLI-specific usage text to the standard flag package.
func SetUsage(synopsis, description string) {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s\n\n%s\n", synopsis, description)
		hasFlags := false
		flag.VisitAll(func(*flag.Flag) { hasFlags = true })
		if hasFlags {
			fmt.Fprintln(flag.CommandLine.Output(), "\nOptions:")
			flag.PrintDefaults()
		}
	}
}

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
