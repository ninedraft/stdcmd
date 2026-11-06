package main

import (
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"hash"
	"io"
	"os"

	"github.com/ninedraft/stdcmd/internal/input"
	"github.com/ninedraft/stdcmd/internal/run"
)

func main() {
	run.Main(func() (code int, resultErr error) {
		inputName := "-"
		variant := "512"
		flag.StringVar(&inputName, "in", inputName, "input file, or - for stdin")
		flag.StringVar(&variant, "variant", variant, "digest variant: 512, 384, 512/256, or 512/224")
		run.SetUsage(`Usage: sha512 [-in file] [-variant name]
Write a SHA-512-family digest of one byte stream as lowercase hexadecimal.`)
		flag.Parse()
		if flag.NArg() != 0 {
			return 1, errors.New("unexpected positional arguments")
		}

		var hash hash.Hash
		switch variant {
		case "512":
			hash = sha512.New()
		case "384":
			hash = sha512.New384()
		case "512/256":
			hash = sha512.New512_256()
		case "512/224":
			hash = sha512.New512_224()
		default:
			return 1, fmt.Errorf("unsupported SHA-512 variant %q", variant)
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

		if _, err := io.Copy(hash, in); err != nil {
			return 1, fmt.Errorf("reading input: %w", err)
		}
		if _, err := fmt.Fprintln(os.Stdout, hex.EncodeToString(hash.Sum(nil))); err != nil {
			return 1, fmt.Errorf("writing digest: %w", err)
		}
		return 0, nil
	})
}
