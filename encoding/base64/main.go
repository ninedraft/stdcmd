package main

import (
	"encoding/base64"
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
		decode := flag.Bool("d", false, "decode Base64 input")
		url := flag.Bool("url", false, "use the URL-safe alphabet")
		raw := flag.Bool("raw", false, "omit padding when encoding")
		run.SetUsage(`Usage: base64 [-in file] [-d] [-url] [-raw]
Encode or decode one byte stream as Base64. -url selects the URL-safe alphabet; -raw omits padding.`)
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

		encoding := base64.StdEncoding
		if *url {
			encoding = base64.URLEncoding
		}
		if *raw {
			encoding = encoding.WithPadding(base64.NoPadding)
		}
		var processErr error
		if *decode {
			_, processErr = io.Copy(os.Stdout, base64.NewDecoder(encoding, in))
		} else {
			writer := base64.NewEncoder(encoding, os.Stdout)
			_, processErr = io.Copy(writer, in)
			processErr = errors.Join(processErr, writer.Close())
		}
		if processErr != nil {
			return 1, fmt.Errorf("base64: %w", processErr)
		}
		return 0, nil
	})
}
