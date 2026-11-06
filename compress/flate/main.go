package main

import (
	"compress/flate"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/ninedraft/stdcmd/internal/input"
	"github.com/ninedraft/stdcmd/internal/run"
)

func main() {
	run.Main(func() (code int, resultErr error) {
		inputName := "-"
		flag.StringVar(&inputName, "in", inputName, "input file, or - for stdin")
		outputName := "-"
		flag.StringVar(&outputName, "out", outputName, "output file, or - for stdout")
		decompress := flag.Bool("d", false, "decompress raw DEFLATE input")
		level := flate.DefaultCompression
		flag.IntVar(&level, "level", level, "compression level (-2 or -1 through 9)")
		run.SetUsage(`Usage: flate [-in file] [-out file] [-d] [-level n]
Compress or decompress one byte stream using raw DEFLATE. Compression level applies only when compressing.`)
		flag.Parse()

		if flag.NArg() != 0 {
			return 1, errors.New("unexpected positional arguments")
		}
		levelSet := false
		flag.Visit(func(f *flag.Flag) {
			if f.Name == "level" {
				levelSet = true
			}
		})
		if *decompress && levelSet {
			return 1, errors.New("-level cannot be used with -d")
		}
		if level < flate.HuffmanOnly || level > flate.BestCompression {
			return 1, fmt.Errorf("invalid compression level: %d", level)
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

		if outputName == "" || outputName == "-" {
			if err := transform(os.Stdout, in, *decompress, level); err != nil {
				return 1, fmt.Errorf("flate: %w", err)
			}
			return 0, nil
		}
		if inputName != "" && inputName != "-" {
			inputInfo, err := os.Stat(inputName)
			if err != nil {
				return 1, fmt.Errorf("checking input: %w", err)
			}
			outputInfo, err := os.Stat(outputName)
			if err == nil && os.SameFile(inputInfo, outputInfo) {
				return 1, errors.New("input and output refer to the same file")
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return 1, fmt.Errorf("checking output: %w", err)
			}
		}
		if err := writeFile(outputName, in, *decompress, level); err != nil {
			return 1, fmt.Errorf("writing output: %w", err)
		}
		return 0, nil
	})
}

func transform(dst io.Writer, src io.Reader, decompress bool, level int) error {
	if decompress {
		reader := flate.NewReader(src)
		_, copyErr := io.Copy(dst, reader)
		return errors.Join(copyErr, reader.Close())
	}
	writer, err := flate.NewWriter(dst, level)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(writer, src)
	return errors.Join(copyErr, writer.Close())
}

func writeFile(name string, src io.Reader, decompress bool, level int) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".flate-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	published := false
	defer func() {
		if !published {
			err = errors.Join(err, os.Remove(tmpName))
		}
	}()

	err = transform(tmp, src, decompress, level)
	if err == nil {
		err = tmp.Sync()
	}
	err = errors.Join(err, tmp.Close())
	if err != nil {
		return err
	}
	// Replacing an existing destination with Rename is platform-dependent (notably on Windows).
	if err := os.Rename(tmpName, name); err != nil {
		return err
	}
	published = true
	return nil
}
