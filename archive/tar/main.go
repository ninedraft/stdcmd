package main

import (
	"archive/tar"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ninedraft/stdcmd/internal/run"
)

func main() {
	run.Main(func() (code int, resultErr error) {
		outName := "-"
		flag.StringVar(&outName, "out", outName, "TAR output file, or - for stdout")
		mtime := int64(0)
		flag.Int64Var(&mtime, "mtime", mtime, "Unix timestamp in seconds for all entries")
		run.SetUsage(`Usage: tar [-out file] [-mtime seconds] <directory>
Create a TAR archive of a directory's contents, including files, directories, and symbolic links.`)

		flag.Parse()

		if flag.NArg() != 1 {
			return 1, errors.New("expected exactly one input directory")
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
		inputRoot, err := os.OpenRoot(root)
		if err != nil {
			return 1, fmt.Errorf("opening input directory: %w", err)
		}
		defer func() { resultErr = errors.Join(resultErr, inputRoot.Close()) }()
		fsys := inputRoot.FS()

		if outName == "-" {
			return 0, writeArchive(os.Stdout, fsys, time.Unix(mtime, 0))
		}
		if outName == "" {
			return 1, errors.New("output path must not be empty")
		}
		return 0, writeFile(outName, root, fsys, time.Unix(mtime, 0))
	})
}

func writeFile(name, root string, fsys fs.FS, mtime time.Time) (err error) {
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

	tmp, err := os.CreateTemp(filepath.Dir(dest), ".tar-*")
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

	err = writeArchive(tmp, fsys, mtime)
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

func writeArchive(dst io.Writer, fsys fs.FS, mtime time.Time) error {
	writer := tar.NewWriter(dst)
	var names []string
	walkErr := fs.WalkDir(fsys, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		name := path
		if entry.IsDir() {
			name += "/"
		}
		names = append(names, name)
		return nil
	})
	if walkErr == nil {
		slices.Sort(names)
		for _, name := range names {
			if err := writeEntry(writer, fsys, name, mtime); err != nil {
				walkErr = err
				break
			}
		}
	}
	return errors.Join(walkErr, writer.Close())
}

func writeEntry(writer *tar.Writer, fsys fs.FS, name string, mtime time.Time) error {
	path := strings.TrimSuffix(name, "/")
	info, err := fs.Lstat(fsys, path)
	if err != nil {
		return err
	}
	mode := info.Mode()
	var link string
	switch {
	case mode.IsRegular(), mode.IsDir():
	case mode&fs.ModeSymlink != 0:
		link, err = fs.ReadLink(fsys, path)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported file type: %s", name)
	}

	header, err := tar.FileInfoHeader(info, link)
	if err != nil {
		return err
	}
	header.Name = name
	header.ModTime = mtime
	header.AccessTime = time.Time{}
	header.ChangeTime = time.Time{}
	header.Uid, header.Gid = 0, 0
	header.Uname, header.Gname = "", ""
	header.PAXRecords = nil
	if err := writer.WriteHeader(header); err != nil || !mode.IsRegular() {
		return err
	}

	file, err := fsys.Open(path)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(writer, file)
	return errors.Join(copyErr, file.Close())
}
