package docs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/ryangerardwilson/nebula/s3"
)

const (
	// bucket is the nebula s3 bucket that holds the documents. The object
	// is the document; nothing is kept on the disk.
	bucket = "docs"
	// marker is the object that keeps an empty directory. It is never a row.
	marker = ".dir"
)

// segmentRE is one key segment as nebula s3 accepts it (checkKey in
// nebula/s3/name.go).
var segmentRE = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// entry is one row of a listing: a directory, the next segment of a key, or
// a document.
type entry struct {
	Name string
	Dir  bool
}

// isDocument reports a .md or .xlsx name. The suffix match ignores case.
func isDocument(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".xlsx")
}

func isWorkbook(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".xlsx")
}

// checkSegment refuses a name that is not one legal key segment.
func checkSegment(name string) error {
	switch {
	case name == "":
		return errors.New("the name is empty")
	case strings.Contains(name, "/"):
		return errors.New("the name has a slash")
	case name == "." || name == ".." || name == marker || !segmentRE.MatchString(name):
		return fmt.Errorf("%s is not a legal name: use letters, digits, '.', '_', and '-'", name)
	}
	return nil
}

// checkDocument refuses a name that is not a .md or .xlsx document name.
func checkDocument(name string) error {
	if err := checkSegment(name); err != nil {
		return err
	}
	if !isDocument(name) {
		return fmt.Errorf("%s is not a document: the name must end in .md or .xlsx", name)
	}
	if name[0] == '.' && strings.Count(name, ".") == 1 {
		return fmt.Errorf("%s has no name before the suffix", name)
	}
	return nil
}

// join puts a name under a prefix. The root prefix is empty.
func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "/" + name
}

// parent is the prefix above prefix.
func parent(prefix string) string {
	if i := strings.LastIndex(prefix, "/"); i >= 0 {
		return prefix[:i]
	}
	return ""
}

// docStore is the remote document store used by the docs screen.
type docStore interface {
	ensure(ctx context.Context) error
	list(ctx context.Context, prefix string) ([]entry, error)
	create(ctx context.Context, prefix, name string) (string, error)
	mkdir(ctx context.Context, prefix, name string) (string, error)
	remove(ctx context.Context, prefix string, row entry) error
	rename(ctx context.Context, prefix string, row entry, name string) (string, error)
	move(ctx context.Context, prefix string, row entry, dest string) (string, error)
	get(ctx context.Context, key, local string) error
	put(ctx context.Context, local, key string) error
}

// isOffline reports an error caused by losing connectivity to the remote store.
func isOffline(err error) bool {
	return s3.Unreachable(err) || errors.Is(err, context.DeadlineExceeded)
}

// mergeEntries combines two directory listings without duplicates, sorting
// directories first and then documents by name.
func mergeEntries(a, b []entry) []entry {
	if len(b) == 0 {
		return a
	}
	if len(a) == 0 {
		return b
	}
	seen := make(map[entry]bool, len(a)+len(b))
	out := make([]entry, 0, len(a)+len(b))
	for _, row := range a {
		if !seen[row] {
			seen[row] = true
			out = append(out, row)
		}
	}
	for _, row := range b {
		if !seen[row] {
			seen[row] = true
			out = append(out, row)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Dir != out[j].Dir {
			return out[i].Dir
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// store is the docs bucket in nebula s3, called in process.
type store struct{}


// ensure makes the bucket when it is missing.
func (store) ensure(ctx context.Context) error {
	ok, err := s3.BucketExists(ctx, bucket)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	return s3.MakeBucket(ctx, bucket)
}

// under lists every key below prefix. The root prefix lists the bucket.
func (store) under(ctx context.Context, prefix string) ([]string, error) {
	objects, err := s3.List(ctx, bucket, prefix)
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, object := range objects {
		if prefix == "" || strings.HasPrefix(object.Key, prefix+"/") {
			keys = append(keys, object.Key)
		}
	}
	return keys, nil
}

// list is the listing of one prefix: directories first, then documents, each
// by name. A marker is not a row, and an object that is not a document is
// left out.
func (s store) list(ctx context.Context, prefix string) ([]entry, error) {
	keys, err := s.under(ctx, prefix)
	if err != nil {
		return nil, err
	}
	return entries(keys, prefix), nil
}

func entries(keys []string, prefix string) []entry {
	dirs := map[string]bool{}
	var docs []string
	for _, key := range keys {
		rest := key
		if prefix != "" {
			rest = strings.TrimPrefix(key, prefix+"/")
		}
		if dir, _, ok := strings.Cut(rest, "/"); ok {
			dirs[dir] = true
			continue
		}
		if rest != marker && isDocument(rest) {
			docs = append(docs, rest)
		}
	}
	rows := make([]entry, 0, len(dirs)+len(docs))
	for dir := range dirs {
		rows = append(rows, entry{Name: dir, Dir: true})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	sort.Strings(docs)
	for _, doc := range docs {
		rows = append(rows, entry{Name: doc})
	}
	return rows
}

// taken reports whether name under prefix is already a document or a
// directory.
func (s store) taken(ctx context.Context, prefix, name string) (bool, error) {
	key := join(prefix, name)
	ok, err := s3.Exists(ctx, bucket, key)
	if err != nil || ok {
		return ok, err
	}
	return s.isDir(ctx, key)
}

// isDir reports whether any key, a marker included, sits under prefix.
func (s store) isDir(ctx context.Context, prefix string) (bool, error) {
	if prefix == "" {
		return true, nil
	}
	keys, err := s.under(ctx, prefix)
	return len(keys) > 0, err
}

// putBytes stores body at key through a temp file.
func putBytes(ctx context.Context, key string, body []byte) error {
	file, err := os.CreateTemp("", "r2d2-docs-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(body); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return s3.Put(ctx, file.Name(), bucket, key)
}

// create puts an empty document. xl opens an empty workbook as a blank sheet.
func (s store) create(ctx context.Context, prefix, name string) (string, error) {
	if err := checkDocument(name); err != nil {
		return "", err
	}
	if err := s.refuseTaken(ctx, prefix, name); err != nil {
		return "", err
	}
	key := join(prefix, name)
	return key, putBytes(ctx, key, nil)
}

// mkdir writes the marker of a new directory.
func (s store) mkdir(ctx context.Context, prefix, name string) (string, error) {
	if err := checkSegment(name); err != nil {
		return "", err
	}
	if err := s.refuseTaken(ctx, prefix, name); err != nil {
		return "", err
	}
	dir := join(prefix, name)
	return dir, putBytes(ctx, join(dir, marker), nil)
}

func (s store) refuseTaken(ctx context.Context, prefix, name string) error {
	taken, err := s.taken(ctx, prefix, name)
	if err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("%s already exists", join(prefix, name))
	}
	return nil
}

// remove deletes a document, or the marker of an empty directory. A
// directory that still holds a document or a subdirectory is refused.
func (s store) remove(ctx context.Context, prefix string, row entry) error {
	key := join(prefix, row.Name)
	if !row.Dir {
		if err := s3.Delete(ctx, bucket, key); err != nil {
			return err
		}
		return s.keep(ctx, prefix)
	}
	keys, err := s.under(ctx, key)
	if err != nil {
		return err
	}
	for _, k := range keys {
		if k != join(key, marker) {
			return fmt.Errorf("%s is not empty", key)
		}
	}
	for _, k := range keys {
		if err := s3.Delete(ctx, bucket, k); err != nil {
			return err
		}
	}
	return s.keep(ctx, prefix)
}

// keep writes the marker of prefix when the last key under it is gone, so a
// directory does not vanish when its last document leaves.
func (s store) keep(ctx context.Context, prefix string) error {
	if prefix == "" {
		return nil
	}
	keys, err := s.under(ctx, prefix)
	if err != nil || len(keys) > 0 {
		return err
	}
	return putBytes(ctx, join(prefix, marker), nil)
}

// rename gives a document or a directory a new name in the same prefix. A
// directory moves every key under it, its marker included.
func (s store) rename(ctx context.Context, prefix string, row entry, name string) (string, error) {
	check := checkDocument
	if row.Dir {
		check = checkSegment
	}
	if err := check(name); err != nil {
		return "", err
	}
	if name == row.Name {
		return "", errors.New("the name is the same")
	}
	if err := s.refuseTaken(ctx, prefix, name); err != nil {
		return "", err
	}
	from, to := join(prefix, row.Name), join(prefix, name)
	if !row.Dir {
		return to, s3.Move(ctx, bucket, from, bucket, to)
	}
	keys, err := s.under(ctx, from)
	if err != nil {
		return "", err
	}
	for _, key := range keys {
		if err := s3.Move(ctx, bucket, key, bucket, to+strings.TrimPrefix(key, from)); err != nil {
			return "", err
		}
	}
	return to, nil
}

// move puts a document into the directory dest, keeping its file name. dest
// is a prefix; empty is the root. It must already be a directory.
func (s store) move(ctx context.Context, prefix string, row entry, dest string) (string, error) {
	if row.Dir {
		return "", errors.New("m moves a document, not a directory")
	}
	dest = strings.Trim(strings.TrimSpace(dest), "/")
	if dest != "" {
		for _, part := range strings.Split(dest, "/") {
			if err := checkSegment(part); err != nil {
				return "", fmt.Errorf("%s is not a directory: %w", dest, err)
			}
		}
	}
	if dest == prefix {
		return "", fmt.Errorf("%s is already in %s", row.Name, shown(dest))
	}
	ok, err := s.isDir(ctx, dest)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("%s is not a directory", dest)
	}
	if err := s.refuseTaken(ctx, dest, row.Name); err != nil {
		return "", err
	}
	to := join(dest, row.Name)
	if err := s3.Move(ctx, bucket, join(prefix, row.Name), bucket, to); err != nil {
		return "", err
	}
	return to, s.keep(ctx, prefix)
}

// shown is a prefix as the screen names it.
func shown(prefix string) string {
	return "/" + prefix
}

// base is the file name of a key.
func base(key string) string {
	return path.Base(key)
}

// get copies a document to local. A failed get writes no object.
func (store) get(ctx context.Context, key, local string) error {
	return s3.Get(ctx, bucket, key, local)
}

// put stores local at key.
func (store) put(ctx context.Context, local, key string) error {
	return s3.Put(ctx, local, bucket, key)
}
