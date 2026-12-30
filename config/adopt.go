package config

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// FormerName is what the app was called, where its files may still be.
const FormerName = "productmanager"

// Adopt copies what the app kept under its former name to where it keeps it now,
// unless something is there already. What there was stays as it is.
func Adopt(former string, folder string) error {
	if _, err := os.Lstat(folder); !errors.Is(err, fs.ErrNotExist) {
		return err // nil when it is there
	}
	if info, err := os.Stat(former); errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return nil
	} else if err != nil {
		return fmt.Errorf("looking for what was in %s: %w", former, err)
	}
	// Under another name until all of it is there, so that half of it is never
	// taken for the whole.
	partly, err := os.MkdirTemp(filepath.Dir(folder), filepath.Base(folder)+"-copying-")
	if err != nil {
		return fmt.Errorf("copying %s: %w", former, err)
	}
	defer func() { _ = os.RemoveAll(partly) }()
	err = filepath.WalkDir(former, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		inside, err := filepath.Rel(former, path)
		if err != nil {
			return err
		}
		switch target := filepath.Join(partly, inside); {
		case inside == ".":
			return nil
		case entry.IsDir():
			return os.Mkdir(target, 0o700)
		case entry.Type().IsRegular():
			return copyFile(path, target)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("copying %s: %w", former, err)
	}
	if err := os.Rename(partly, folder); err != nil {
		return fmt.Errorf("copying %s: %w", former, err)
	}
	return nil
}

// copyFile copies a file for the user alone, as it says what they plan, with the
// time it was changed: projects are listed by it.
func copyFile(from string, to string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close()
	info, err := source.Stat()
	if err != nil {
		return err
	}
	target, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(target, source)
	if err == nil {
		err = target.Sync()
	}
	if closed := target.Close(); err == nil {
		err = closed
	}
	if err != nil {
		return err
	}
	return os.Chtimes(to, info.ModTime(), info.ModTime())
}
