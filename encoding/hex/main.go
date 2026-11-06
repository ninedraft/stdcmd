package main

import (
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
		decode := flag.Bool("d", false, "decode hexadecimal input")
		run.SetUsage(`Usage: hex [-in file] [-d]
Encode one byte stream as lowercase hexadecimal, or decode hexadecimal when -d is set.`)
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

		var processErr error
		if *decode {
			_, processErr = io.Copy(os.Stdout, hex.NewDecoder(in))
		} else {
			_, processErr = io.Copy(hex.NewEncoder(os.Stdout), in)
		}
		if processErr != nil {
			return 1, fmt.Errorf("hex: %w", processErr)
		}
		return 0, nil
	})
}
