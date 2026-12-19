package books

import (
	"context"
	"regexp"
	"sort"
	"strings"

	"github.com/ryangerardwilson/nebula/s3"
)

const bucket = "books"

var segmentRE = regexp.MustCompile(`^[A-Za-z0-9._ -]+$`)

type entry struct {
	Name string
	Dir  bool
}

func isBook(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".pdf") && segmentRE.MatchString(name)
}

func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "/" + name
}

func parent(prefix string) string {
	if i := strings.LastIndex(prefix, "/"); i >= 0 {
		return prefix[:i]
	}
	return ""
}

type store struct{}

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

func (s store) list(ctx context.Context, prefix string) ([]entry, error) {
	keys, err := s.under(ctx, prefix)
	if err != nil {
		return nil, err
	}
	return entries(keys, prefix), nil
}

func entries(keys []string, prefix string) []entry {
	dirs := map[string]bool{}
	var books []string
	for _, key := range keys {
		rest := key
		if prefix != "" {
			rest = strings.TrimPrefix(key, prefix+"/")
		}
		if dir, _, ok := strings.Cut(rest, "/"); ok {
			dirs[dir] = true
			continue
		}
		if isBook(rest) {
			books = append(books, rest)
		}
	}
	rows := make([]entry, 0, len(dirs)+len(books))
	for dir := range dirs {
		rows = append(rows, entry{Name: dir, Dir: true})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	sort.Strings(books)
	for _, book := range books {
		rows = append(rows, entry{Name: book})
	}
	return rows
}

func (store) get(ctx context.Context, key, local string) error {
	return s3.Get(ctx, bucket, key, local)
}
