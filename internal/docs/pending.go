package docs

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// outbox owns unsaved local edits under <data>/r2d2/docs/pending, mirroring
// each document's bucket key. It never touches ~/Documents.
type outbox struct {
	root string
}

func newOutbox() outbox {
	dir, err := defaultPendingDir()
	if err != nil {
		return outbox{}
	}
	return outbox{root: dir}
}

// defaultPendingDir is $XDG_DATA_HOME/r2d2/docs/pending when XDG_DATA_HOME is
// absolute, otherwise ~/.local/share/r2d2/docs/pending.
func defaultPendingDir() (string, error) {
	if base := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(base) {
		return filepath.Join(base, "r2d2", "docs", "pending"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "r2d2", "docs", "pending"), nil
}

// checkKeyPath verifies that key is a legal document path (one or more valid
// segments ending in a valid document name).
func checkKeyPath(key string) error {
	if key == "" || strings.HasPrefix(key, "/") || strings.HasSuffix(key, "/") {
		return fmt.Errorf("%q is not a legal document key", key)
	}
	parts := strings.Split(key, "/")
	for _, dir := range parts[:len(parts)-1] {
		if err := checkSegment(dir); err != nil {
			return err
		}
	}
	return checkDocument(parts[len(parts)-1])
}

func (o outbox) filePath(key string) (string, error) {
	if o.root == "" {
		return "", errors.New("no pending directory: set HOME or XDG_DATA_HOME")
	}
	if err := checkKeyPath(key); err != nil {
		return "", err
	}
	return filepath.Join(o.root, filepath.FromSlash(key)), nil
}

// path returns the local pending file for key when one exists.
func (o outbox) path(key string) (string, bool) {
	dst, err := o.filePath(key)
	if err != nil {
		return "", false
	}
	info, err := os.Stat(dst)
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	return dst, true
}

// save atomically copies src into the pending outbox at key.
func (o outbox) save(key, src string) (string, error) {
	dst, err := o.filePath(key)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return "", err
	}
	ok = true
	return dst, nil
}

// copyTo copies the pending file for key to dst so an editor can work on a
// separate temp file without mutating the outbox in place.
func (o outbox) copyTo(key, dst string) error {
	src, ok := o.path(key)
	if !ok {
		return os.ErrNotExist
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// remove deletes the pending file for key and prunes empty parent directories
// up to the outbox root.
func (o outbox) remove(key string) error {
	dst, err := o.filePath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	root := filepath.Clean(o.root)
	for dir := filepath.Dir(dst); dir != root && strings.HasPrefix(dir, root+string(filepath.Separator)); dir = filepath.Dir(dir) {
		if err := os.Remove(dir); err != nil {
			break
		}
	}
	return nil
}

// keys lists every valid pending document key in sorted order.
func (o outbox) keys() ([]string, error) {
	if o.root == "" {
		return nil, nil
	}
	if _, err := os.Stat(o.root); os.IsNotExist(err) {
		return nil, nil
	}
	var out []string
	err := filepath.WalkDir(o.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), ".tmp-") {
			return nil
		}
		rel, err := filepath.Rel(o.root, p)
		if err != nil {
			return nil
		}
		key := filepath.ToSlash(rel)
		if checkKeyPath(key) == nil {
			out = append(out, key)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}
