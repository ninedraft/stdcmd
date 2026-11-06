package main

import (
	"archive/zip"

	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ninedraft/stdcmd/internal/output"
	"github.com/ninedraft/stdcmd/internal/run"
)

var errNeedInput = errors.New("need input dir or file")

func main() {
	run.Main(func() (int, error) {
		outName := ""
		flag.StringVar(&outName, "o", outName, "output file, if not defined or empty or -, then stdout")

		store := false
		flag.BoolVar(&store, "store", store, "store without compression")

		glob := ""
		flag.StringVar(&glob, "glob", glob, "glob filter, no ** support")

		flag.Parse()

		if flag.NArg() == 0 {
			return 1, errNeedInput
		}

		if _, err := filepath.Match(glob, ""); err != nil {
			return 1, fmt.Errorf("bad glob filter: %w", err)
		}

		fsys, err := os.OpenRoot(flag.Arg(0))
		if err != nil {
			return 10, fmt.Errorf("opening input dir: %w", err)
		}
		defer fsys.Close()

		out, err := output.Output(outName, os.Stdout, 0666)
		if err != nil {
			return 1, fmt.Errorf("opening output: %w", err)
		}
		defer out.Close()

		writer := zip.NewWriter(out)

		if err := addFs(writer, fsys.FS(), store, glob); err != nil {
			return 100, fmt.Errorf("creating archive: %w", err)
		}

		if err := writer.Close(); err != nil {
			return 100, fmt.Errorf("writing archive: %w", err)
		}

		if err := out.Close(); err != nil {
			return 100, fmt.Errorf("writing archive: %w", err)
		}

		return 0, nil
	})
}

func addFs(wr *zip.Writer, fsys fs.FS, store bool, glob string) error {
	method := zip.Deflate
	if store {
		method = zip.Store
	}

	match := func(filename string) bool {
		ok, _ := filepath.Match(glob, filename)
		return ok
	}

	if glob == "" {
		match = func(string) bool { return true }
	}

	return fs.WalkDir(fsys, ".",
		func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if name == "." {
				return nil
			}
			if !d.IsDir() && !match(name) {
				return nil
			}

			info, err := d.Info()
			if err != nil {
				return err
			}
			if !d.IsDir() && !info.Mode().IsRegular() {
				return errors.New("zip: cannot add non-regular file")
			}

			h, err := zip.FileInfoHeader(info)
			if err != nil {
				return err
			}
			h.Name = name
			if d.IsDir() {
				h.Name += "/"
			}

			h.Method = method

			fw, err := wr.CreateHeader(h)
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			f, err := fsys.Open(name)
			if err != nil {
				return err
			}
			defer f.Close()

			_, err = io.Copy(fw, f)
			return err
		})
}
