package main

import (
	"compress/flate"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/ninedraft/stdcmd/internal/input"
	"github.com/ninedraft/stdcmd/internal/output"
	"github.com/ninedraft/stdcmd/internal/run"
)

var validCompressions = []int{
	-2, -1, 0, 1, 9,
}

var errInvalidLevel = fmt.Errorf("invalid compression level, only %v are supported", validCompressions)

func main() {
	run.Main(func() (int, error) {
		level := flate.DefaultCompression
		flag.IntVar(&level, "l", level, "compression level\n"+
			`
		 	-2: HuffmanOnly disables Lempel-Ziv match searching and only performs Huffman entropy encoding.
			-1: Default compression
			 0: No compression
			 1: Best speed
			 9: Best compression
			`)

		inputName := ""
		flag.StringVar(&inputName, "i", inputName, "input name, stdin if - or not defined")

		outName := ""
		flag.StringVar(&outName, "o", outName, "output file, if not defined or empty or -, then stdout")

		flag.Parse()

		if !slices.Contains(validCompressions, level) {
			return 1, fmt.Errorf("%w: level=%d", errInvalidLevel, level)
		}

		in, err := input.Input(inputName, os.Stdin)
		if err != nil {
			return 1, fmt.Errorf("input: %w", err)
		}
		defer in.Close()

		out, err := output.Output(outName, os.Stdout, 0666)
		if err != nil {
			return 1, fmt.Errorf("opening output: %w", err)
		}
		defer out.Close()

		writer, err := flate.NewWriter(out, level)
		if err != nil {
			return 10, fmt.Errorf("flate: %w", err)
		}
		defer writer.Flush()

		if _, err := io.Copy(writer, in); err != nil {
			return 100, fmt.Errorf("flate: %w", err)
		}

		return 0, nil
	})
}
