package skills

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	c3poskills "github.com/ryangerardwilson/c3po/skills"
)

// tier is where a skill is stored. A public skill is a directory in the
// skills repository; a private skill is one SKILL.md in c3po's private
// store. Each tier has its own list.
type tier string

const (
	tierPublic  tier = "public"
	tierPrivate tier = "private"
)

// store is the c3po skills functions. r2d2 calls them in process and never
// runs the c3po command; c3po makes every skill write and refuses an agent.
type store struct {
	save    func(c3poskills.Request) (c3poskills.Result, error)
	remove  func(c3poskills.Request) (c3poskills.Result, error)
	rename  func(c3poskills.Request) (c3poskills.Result, error)
	get     func(c3poskills.Request) (c3poskills.Result, error)
	list    func(c3poskills.Request) ([]string, error)
	promote func(c3poskills.Request, io.Writer) (c3poskills.Result, error)
	sync    func(c3poskills.Request) error
}

// c3poStore is the exported c3po skills functions.
func c3poStore() store {
	return store{
		save:    c3poskills.Save,
		remove:  c3poskills.Remove,
		rename:  c3poskills.Rename,
		get:     c3poskills.Get,
		list:    c3poskills.List,
		promote: c3poskills.Promote,
		sync:    c3poskills.Sync,
	}
}

// privateNames lists the private skills through c3po.
func (s store) privateNames() ([]string, error) {
	return s.list(c3poskills.Request{Tier: string(tierPrivate)})
}

// stage puts a skill in a new directory under root, outside the checkout,
// and returns the SKILL.md vim opens there. from is the skill directory to
// copy, or empty for a new skill whose SKILL.md starts with the frontmatter scaffold.
func stage(root, name, from string) (string, error) {
	draft, err := os.MkdirTemp(root, "r2d2-skill-")
	if err != nil {
		return "", err
	}
	dir := filepath.Join(draft, name)
	if from == "" {
		err = os.Mkdir(dir, 0o755)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skillScaffold(name)), 0o644)
		}
	} else {
		err = copyDir(from, dir)
	}
	if err != nil {
		_ = os.RemoveAll(draft)
		return "", err
	}
	return filepath.Join(dir, "SKILL.md"), nil
}

// stagePrivate puts the private skill name in a new draft under root, with
// the SKILL.md c3po get writes, and returns that SKILL.md.
func stagePrivate(root, name string, s store) (string, error) {
	path, err := stage(root, name, "")
	if err != nil {
		return "", err
	}
	if _, err := s.get(c3poskills.Request{Tier: string(tierPrivate), Name: name, Path: path}); err != nil {
		unstage(path)
		return "", err
	}
	return path, nil
}

// unstage removes the draft that stage made for path.
func unstage(path string) {
	_ = os.RemoveAll(filepath.Dir(filepath.Dir(path)))
}

// copyDir copies the files, links, and directories under src to dst.
func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch {
		case entry.IsDir():
			return os.MkdirAll(target, 0o755)
		case entry.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case !info.Mode().IsRegular():
			return fmt.Errorf("%s is not a file", path)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, body, info.Mode().Perm())
	})
}
