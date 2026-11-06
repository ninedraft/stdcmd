package main

import (
	"archive/zip"
	"compress/flate"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ninedraft/stdcmd/internal/run"
)

func main() {
	run.Main(func() (code int, resultErr error) {
		outName := "-"
		flag.StringVar(&outName, "out", outName, "ZIP output file, or - for stdout")
		level := flate.DefaultCompression
		flag.IntVar(&level, "level", level, "compression level (-2 or -1 through 9)")
		store := flag.Bool("store", false, "store files without compression")
		glob := flag.String("glob", "", "include files matching this glob")
		run.SetUsage(`Usage: zip [-out file] [-level n] [-store] [-glob pattern] <directory>
Create a ZIP archive of a directory's contents. By default files are compressed with DEFLATE; -store stores them without compression.`)
		flag.Parse()

		if flag.NArg() != 1 {
			return 1, errors.New("expected exactly one input directory")
		}
		if level < flate.HuffmanOnly || level > flate.BestCompression {
			return 1, fmt.Errorf("invalid compression level: %d", level)
		}
		if _, err := filepath.Match(*glob, ""); err != nil {
			return 1, fmt.Errorf("bad glob filter: %w", err)
		}

		root, err := filepath.Abs(flag.Arg(0))
		if err != nil {
			return 1, fmt.Errorf("resolving input directory: %w", err)
		}
		root, err = filepath.EvalSymlinks(root)
		if err != nil {
			return 1, fmt.Errorf("resolving input directory: %w", err)
		}
		info, err := os.Stat(root)
		if err != nil {
			return 1, fmt.Errorf("opening input directory: %w", err)
		}
		if !info.IsDir() {
			return 1, fmt.Errorf("input is not a directory: %s", flag.Arg(0))
		}
		fsys, err := os.OpenRoot(root)
		if err != nil {
			return 1, fmt.Errorf("opening input directory: %w", err)
		}
		defer func() {
			if err := fsys.Close(); err != nil {
				code = 1
				resultErr = errors.Join(resultErr, fmt.Errorf("closing input directory: %w", err))
			}
		}()

		if outName == "" || outName == "-" {
			return 0, writeArchive(os.Stdout, fsys.FS(), *store, level, *glob)
		}
		return 0, writeFile(outName, root, fsys.FS(), *store, level, *glob)
	})
}

func writeFile(name, root string, fsys fs.FS, store bool, level int, glob string) (err error) {
	dest, err := filepath.Abs(name)
	if err != nil {
		return fmt.Errorf("resolving output path: %w", err)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(dest))
	if err != nil {
		return fmt.Errorf("resolving output directory: %w", err)
	}
	dest = filepath.Join(parent, filepath.Base(dest))
	if rel, err := filepath.Rel(root, dest); err != nil {
		return fmt.Errorf("checking output path: %w", err)
	} else if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return errors.New("output file must be outside the input directory")
	}

	tmp, err := os.CreateTemp(filepath.Dir(dest), ".zip-*")
	if err != nil {
		return fmt.Errorf("creating temporary output: %w", err)
	}
	tmpName := tmp.Name()
	published := false
	defer func() {
		if !published {
			err = errors.Join(err, os.Remove(tmpName))
		}
	}()

	err = writeArchive(tmp, fsys, store, level, glob)
	if err == nil {
		err = tmp.Sync()
	}
	err = errors.Join(err, tmp.Close())
	if err != nil {
		return fmt.Errorf("writing output: %w", err)
	}
	// Replacement of an existing destination with Rename is platform-dependent (notably on Windows).
	if err := os.Rename(tmpName, dest); err != nil {
		return fmt.Errorf("publishing output: %w", err)
	}
	published = true
	return nil
}

func writeArchive(dst io.Writer, fsys fs.FS, store bool, level int, glob string) error {
	writer := zip.NewWriter(dst)
	if !store {
		writer.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
			return flate.NewWriter(w, level)
		})
	}
	return errors.Join(addFS(writer, fsys, store, glob), writer.Close())
}

func addFS(wr *zip.Writer, fsys fs.FS, store bool, glob string) error {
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

	return fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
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
			return fmt.Errorf("zip: cannot add non-regular file: %s", name)
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = name
		if d.IsDir() {
			header.Name += "/"
		}
		header.Method = method
		fileWriter, err := wr.CreateHeader(header)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		file, err := fsys.Open(name)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(fileWriter, file)
		return errors.Join(copyErr, file.Close())
	})
}
