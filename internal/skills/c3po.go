package skills

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// tier is where a skill is stored. Only a public skill reaches the skills
// repository; c3po routes a save from the tier alone.
type tier string

const (
	tierPublic  tier = "public"
	tierPrivate tier = "private"
	// c3poTimeout bounds one c3po skill command. A save commits and pushes.
	c3poTimeout = 3 * time.Minute
)

func (t tier) other() tier {
	if t == tierPrivate {
		return tierPublic
	}
	return tierPrivate
}

// c3poFunc runs one c3po command and returns its standard output.
type c3poFunc func(ctx context.Context, args ...string) (string, error)

// runC3PO runs c3po with stdin closed. The environment passes through as it
// is, so a caller c3po counts as an agent stays refused. An error carries
// what c3po printed.
func runC3PO(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, c3poTimeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "c3po", args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.String(), nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("c3po is not on PATH")
	}
	text := oneLine(stderr.String())
	if text == "" {
		text = oneLine(stdout.String())
	}
	if text == "" {
		text = err.Error()
	}
	return stdout.String(), errors.New(text)
}

// saveArgs writes the skill directory at path as name in the given tier.
func saveArgs(t tier, name, path, checkout string) []string {
	return []string{"skills", "save", "--tier", string(t), "--name", name, "--path", path, "--repo", checkout}
}

func removeArgs(name, checkout string) []string {
	return []string{"skills", "remove", "--tier", string(tierPublic), "--name", name, "--repo", checkout}
}

func renameArgs(from, to, checkout string) []string {
	return []string{"skills", "rename", "--tier", string(tierPublic), "--from", from, "--to", to, "--repo", checkout}
}

// promoteArgs prints the diff a promotion would make. Only apply writes.
func promoteArgs(name, checkout string, apply bool) []string {
	args := []string{"skills", "promote", "--name", name, "--repo", checkout}
	if apply {
		args = append(args, "--apply")
	}
	return args
}

// stage puts a skill in a new directory under root, outside the checkout,
// and returns the SKILL.md vim opens there. from is the skill directory to
// copy, or empty for a new skill with an empty SKILL.md.
func stage(root, name, from string) (string, error) {
	draft, err := os.MkdirTemp(root, "r2d2-skill-")
	if err != nil {
		return "", err
	}
	dir := filepath.Join(draft, name)
	if from == "" {
		err = os.Mkdir(dir, 0o755)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, "SKILL.md"), nil, 0o644)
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
