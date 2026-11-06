package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ninedraft/stdcmd/internal/input"
	"github.com/ninedraft/stdcmd/internal/run"
)

func main() {
	run.Main(func() (code int, resultErr error) {
		inputName := "-"
		flag.StringVar(&inputName, "in", inputName, "input file, or - for stdin")
		run.SetUsage(`Usage: sha256 [-in file]
Write the SHA-256 digest of one byte stream as lowercase hexadecimal.`)
		flag.Parse()
		if flag.NArg() != 0 {
			return 1, errors.New("unexpected positional arguments")
		}

		in, err := input.Input(inputName, os.Stdin)
		if err != nil {
			return 1, fmt.Errorf("opening input: %w", err)
		}
		defer func() {
			if err := in.Close(); err != nil {
				code = 1
				resultErr = errors.Join(resultErr, fmt.Errorf("closing input: %w", err))
			}
		}()

		hash := sha256.New()
		if _, err := io.Copy(hash, in); err != nil {
			return 1, fmt.Errorf("reading input: %w", err)
		}
		if _, err := fmt.Fprintln(os.Stdout, hex.EncodeToString(hash.Sum(nil))); err != nil {
			return 1, fmt.Errorf("writing digest: %w", err)
		}
		return 0, nil
	})
}
