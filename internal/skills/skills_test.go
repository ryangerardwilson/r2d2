package skills

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ryangerardwilson/r2d2/internal/quitcode"
)

// fixture is a bare remote that stands in for GitHub, a working copy path
// that does not exist yet, and the c3po functions the screen calls, which
// write to them; see store.
type fixture struct {
	t        *testing.T
	remote   string
	dir      string
	stage    string     // where the screen puts the drafts vim edits
	private  string     // the fake private store, one directory per skill
	writes   []string   // the c3po writes the screen asked for
	reads    []string   // the c3po lists and gets the screen asked for
	syncErr  error      // returned by the stubbed discovery sync
	gitCalls []string   // the git subcommands r2d2 itself ran
	hosts    *fakeHosts // the hosts of the last model
}

func newFixture(t *testing.T, skills ...string) *fixture {
	t.Helper()
	root := t.TempDir()
	f := &fixture{t: t, remote: filepath.Join(root, "remote.git"), dir: filepath.Join(root, "share", "skills"),
		stage: filepath.Join(root, "drafts"), private: filepath.Join(root, "private")}
	if err := os.Mkdir(f.stage, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("C3PO_ACTOR", "")
	t.Setenv("HOME", root)
	f.git(root, "init", "--quiet", "--bare", "--initial-branch=main", f.remote)
	seed := filepath.Join(root, "seed")
	f.git(root, "clone", "--quiet", f.remote, seed)
	f.write(seed, ".gitkeep", "")
	for _, name := range skills {
		f.write(seed, name+"/SKILL.md", "---\nname: "+name+"\ndescription: d\n---\n")
	}
	f.git(seed, "add", "--all")
	f.git(seed, "commit", "--quiet", "-m", "seed")
	f.git(seed, "push", "--quiet", "origin", "HEAD:refs/heads/main")
	return f
}

func (f *fixture) git(dir string, args ...string) string {
	f.t.Helper()
	out, err := ownerGit(context.Background(), dir, args...)
	if err != nil {
		f.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

// screenGit is the screen's git, recording each subcommand it runs.
func (f *fixture) screenGit(ctx context.Context, dir string, args ...string) (string, error) {
	f.gitCalls = append(f.gitCalls, args[0])
	return runGit(ctx, dir, args...)
}

func (f *fixture) write(dir, rel, body string) {
	f.t.Helper()
	path := filepath.Join(dir, skillRoot, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) repo() *repo {
	return &repo{dir: f.dir, remote: f.remote, git: f.screenGit}
}

// model opens the public list over the working copy as the screen does.
func (f *fixture) model(text string) *model {
	return f.list(tierPublic, text)
}

// list opens the list of tier t as the menu does. vim appends text to the
// file it opens, unless text is empty. c3po is f.store, and the hosts are
// fakes in f.hosts.
func (f *fixture) list(t tier, text string) *model {
	m := &model{
		tier:      t,
		repo:      f.repo(),
		lookVim:   func() (string, error) { return "vim", nil },
		openVim: func(_, path string) error {
			if text == "" {
				return nil
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			filled := strings.Replace(string(body), "\ndescription:\n", "\ndescription: d\n", 1)
			if filled != string(body) {
				if err := os.WriteFile(path, []byte(filled), 0o644); err != nil {
					return err
				}
			}
			return appendText(path, text)
		},
		busy:      func(string) {},
		store:     f.store(),
		stageRoot: f.stage,
	}
	f.hosts = newFakeHosts(f.t, m, f.dir)
	m.hosts, m.run = f.hosts.hosts(), f.hosts.run
	m.open()
	return m
}

func appendText(path, text string) error {
	if text == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteString(text)
	return err
}

// subjects are the commit subjects on the remote main, newest first.
func (f *fixture) subjects() []string {
	return strings.Split(f.git(f.remote, "log", "--format=%s", "main"), "\n")
}

func press(m *model, keys ...string) {
	for _, key := range keys {
		m.handleKey(key)
	}
}

func typeKeys(m *model, text string) {
	for _, r := range text {
		m.handleKey(string(r))
	}
}

func TestOpenClonesAndLists(t *testing.T) {
	f := newFixture(t, "beta", "alpha")
	m := f.model("")
	if m.broken != nil || !m.writable || m.note != "cloned" {
		t.Fatalf("state = %q writable %v broken %v", m.note, m.writable, m.broken)
	}
	if got := strings.Join(m.rows, ","); got != "alpha,beta" {
		t.Fatalf("rows = %q", got)
	}
	press(m, "k")
	if m.cursor != 1 {
		t.Fatalf("k from the first row = %d, want the last", m.cursor)
	}
	press(m, "j")
	if m.cursor != 0 {
		t.Fatalf("j from the last row = %d, want the first", m.cursor)
	}
	press(m, "G")
	if m.cursor != 1 {
		t.Fatalf("G = %d", m.cursor)
	}
	press(m, "g")
	if m.cursor != 0 {
		t.Fatalf("g = %d", m.cursor)
	}
}

func TestReopenFetchesAndFastForwards(t *testing.T) {
	f := newFixture(t, "alpha")
	f.model("")
	other := filepath.Join(t.TempDir(), "other")
	f.git(filepath.Dir(other), "clone", "--quiet", f.remote, other)
	f.write(other, "beta/SKILL.md", "---\nname: beta\n---\n")
	f.git(other, "add", "--all")
	f.git(other, "commit", "--quiet", "-m", "Add beta")
	f.git(other, "push", "--quiet", "origin", "main")
	m := f.model("")
	if m.note != "fast-forwarded 1 commit" || strings.Join(m.rows, ",") != "alpha,beta" {
		t.Fatalf("note %q rows %v", m.note, m.rows)
	}
}

func TestEmptyListSaysNoSkills(t *testing.T) {
	m := newFixture(t).model("")
	press(m, "j", "k", "G", "g")
	if m.cursor != 0 || len(m.rows) != 0 {
		t.Fatalf("cursor %d rows %v", m.cursor, m.rows)
	}
	if !strings.Contains(m.view(), "no skills") {
		t.Fatalf("view = %q", m.view())
	}
	press(m, "enter")
	if m.status != "no skills" {
		t.Fatalf("enter on an empty list = %q", m.status)
	}
}

func TestShortcutsHideUntilQuestionMark(t *testing.T) {
	m := newFixture(t, "alpha").model("")
	if strings.Contains(m.view(), "new skill") {
		t.Fatal("shortcuts before ?")
	}
	press(m, "?")
	if !strings.Contains(m.view(), "new skill") {
		t.Fatal("? did not show the shortcuts")
	}
	press(m, "?")
	if strings.Contains(m.view(), "new skill") {
		t.Fatal("a second ? did not hide the shortcuts")
	}
	if !m.handleKey("q") || m.exit != quitcode.App {
		t.Fatal("q did not quit")
	}
	back := newFixture(t, "alpha").model("")
	if !back.handleKey("h") || back.exit != 0 {
		t.Fatal("h did not go back")
	}
}

func TestNamePromptUsesBlockCursor(t *testing.T) {
	m := newFixture(t, "alpha").model("")
	press(m, "n")
	row, col := m.blockCursor()
	lines := strings.Split(strings.TrimSuffix(m.view(), "\n"), "\n")
	if row != len(lines) || col != len("new skill: ")+1 || !strings.HasSuffix(lines[len(lines)-1], "new skill: ") {
		t.Fatalf("cursor %d,%d prompt %q", row, col, lines[len(lines)-1])
	}
	typeKeys(m, "ab")
	row, col = m.blockCursor()
	if col != len("new skill: ab")+1 {
		t.Fatalf("col %d", col)
	}
	got := blockCursorCodes(row, col)
	want := fmt.Sprintf("\x1b[%d;%dH\x1b[2 q\x1b[?25h", row, col)
	if got != want {
		t.Fatalf("codes %q", got)
	}
	if strings.Contains(m.view(), "new skill: ab_") {
		t.Fatal("the prompt still draws an underscore")
	}
	press(m, "esc")
	if r, c := m.blockCursor(); r != 0 || c != 0 || blockCursorCodes(r, c) != "\x1b[?25l" {
		t.Fatalf("hidden %d,%d %q", r, c, blockCursorCodes(r, c))
	}
}

var sgr = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

func TestViewIsBlackWhiteAndGray(t *testing.T) {
	f := newFixture(t, "alpha", "beta")
	m := f.model("")
	m.status, m.alarm = "push failed", true
	frames := []string{m.view()}
	m.alarm = false
	frames = append(frames, m.view())
	press(m, "?")
	frames = append(frames, m.view())
	allowed := map[string]bool{"0": true, "1": true, "1;97": true, "90": true, "7": true}
	for _, frame := range frames {
		for _, match := range sgr.FindAllStringSubmatch(frame, -1) {
			if !allowed[match[1]] {
				t.Fatalf("style %q is not black, white, or gray", match[1])
			}
		}
	}
}

func TestCreateCommitsAndPushes(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("\nUse it to deploy.\n")
	press(m, "n")
	typeKeys(m, "deploy")
	press(m, "enter")
	if m.naming != nil || m.alarm {
		t.Fatalf("status %q", m.status)
	}
	if got := f.subjects()[0]; got != "Add deploy" {
		t.Fatalf("remote head = %q", got)
	}
	saved, err := os.ReadFile(filepath.Join(f.dir, skillRoot, "deploy", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := skillScaffold("deploy")
	want = strings.Replace(want, "\ndescription:\n", "\ndescription: d\n", 1) + "\nUse it to deploy.\n"
	if string(saved) != want {
		t.Fatalf("SKILL.md = %q", saved)
	}
	if m.rows[m.clamp()] != "deploy" {
		t.Fatalf("cursor on %q", m.rows[m.clamp()])
	}
}

func TestCreateRejectsBadAndTakenNames(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("x")
	for _, name := range []string{"Deploy", "-deploy", "deploy-", "de_ploy", "alpha", strings.Repeat("a", 65), ""} {
		press(m, "n")
		typeKeys(m, name)
		press(m, "enter")
		if m.naming == nil || !m.alarm {
			t.Fatalf("%q: naming %v status %q", name, m.naming, m.status)
		}
		press(m, "esc")
		if m.naming != nil {
			t.Fatal("esc did not cancel")
		}
	}
	if got := f.subjects(); len(got) != 1 {
		t.Fatalf("remote = %v", got)
	}
	entries, _ := os.ReadDir(filepath.Join(f.dir, skillRoot))
	if len(entries) != 2 {
		t.Fatalf("skill root has %d entries", len(entries))
	}
}

func TestCreateEmptiedFileAddsNothing(t *testing.T) {
	f := newFixture(t)
	m := f.model("")
	m.openVim = func(_, path string) error { return os.WriteFile(path, nil, 0o644) }
	press(m, "n")
	typeKeys(m, "deploy")
	press(m, "enter")
	if _, err := os.Stat(m.repo.skillDir("deploy")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("directory left: %v", err)
	}
	if len(f.subjects()) != 1 || len(m.rows) != 0 || len(f.writes) != 0 || len(f.drafts()) != 0 {
		t.Fatalf("committed or listed: %v %v %v %v", f.subjects(), m.rows, f.writes, f.drafts())
	}
}

func TestMissingVimLeavesTheScreenUp(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("x")
	m.lookVim = func() (string, error) { return "", errors.New("not found") }
	press(m, "n")
	typeKeys(m, "deploy")
	press(m, "enter")
	if m.status != "vim is not on PATH" {
		t.Fatalf("status = %q", m.status)
	}
	if _, err := os.Stat(m.repo.skillDir("deploy")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a file was written without vim")
	}
	press(m, "enter")
	if m.status != "vim is not on PATH" || m.handleKey("j") {
		t.Fatalf("status = %q", m.status)
	}
}

func TestEditCommitsOnlyAChange(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("")
	press(m, "enter")
	if m.status != "no change to alpha" || len(f.subjects()) != 1 {
		t.Fatalf("status %q remote %v", m.status, f.subjects())
	}
	m.openVim = func(_, path string) error { return appendText(path, "More.\n") }
	press(m, "enter")
	if got := f.subjects()[0]; got != "Update alpha" {
		t.Fatalf("remote head = %q status %q", got, m.status)
	}
}

func TestRemoveAsksFirst(t *testing.T) {
	f := newFixture(t, "alpha", "beta")
	m := f.model("")
	press(m, "d", "n")
	if len(m.rows) != 2 || m.status != "kept alpha" || len(f.subjects()) != 1 {
		t.Fatalf("cancel: rows %v status %q", m.rows, m.status)
	}
	press(m, "d")
	if !strings.Contains(m.view(), "remove alpha? y/n") {
		t.Fatalf("view = %q", m.view())
	}
	press(m, "y")
	if strings.Join(m.rows, ",") != "beta" {
		t.Fatalf("rows = %v", m.rows)
	}
	if got := f.subjects()[0]; got != "Remove alpha" {
		t.Fatalf("remote head = %q", got)
	}
	if _, err := os.Stat(m.repo.skillDir("alpha")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("alpha is still there")
	}
}

func TestRenameMovesTheSkill(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("")
	original, err := os.ReadFile(m.repo.skillFile("alpha"))
	if err != nil {
		t.Fatal(err)
	}
	press(m, "r", "n")
	if m.renameFrom != "alpha" || m.naming == nil || *m.naming != "alpha" {
		t.Fatalf("prompt from %q naming %v", m.renameFrom, m.naming)
	}
	if _, col := m.blockCursor(); col != len("rename alpha: alpha")+1 {
		t.Fatalf("col %d", col)
	}
	for i := 0; i < len("alpha"); i++ {
		press(m, "backspace")
	}
	typeKeys(m, "beta")
	press(m, "enter")
	if m.alarm || m.naming != nil || m.renameFrom != "" {
		t.Fatalf("status %q", m.status)
	}
	if _, err := os.Stat(m.repo.skillDir("alpha")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("alpha remains")
	}
	got, err := os.ReadFile(m.repo.skillFile("beta"))
	if err != nil || string(got) != string(original) {
		t.Fatalf("bytes %q err %v", got, err)
	}
	if f.subjects()[0] != "Rename alpha to beta" {
		t.Fatalf("head %q", f.subjects()[0])
	}
	if m.rows[m.clamp()] != "beta" {
		t.Fatalf("cursor %v", m.rows)
	}
}

func TestRenameCancelAndUnchangedName(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("")
	before := strings.Join(f.subjects(), ",")
	press(m, "r", "n", "esc")
	if m.naming != nil || m.renameFrom != "" || strings.Join(f.subjects(), ",") != before {
		t.Fatalf("esc status %q subjects %v", m.status, f.subjects())
	}
	press(m, "r", "n", "enter")
	if m.naming != nil || m.status != "no change to alpha" || strings.Join(f.subjects(), ",") != before {
		t.Fatalf("same name status %q subjects %v", m.status, f.subjects())
	}
	press(m, "r", "n")
	for i := 0; i < len("alpha"); i++ {
		press(m, "backspace")
	}
	typeKeys(m, "Deploy")
	press(m, "enter")
	if m.naming == nil || !m.alarm {
		t.Fatalf("bad name status %q", m.status)
	}
	if _, err := os.Stat(m.repo.skillFile("alpha")); err != nil {
		t.Fatal(err)
	}
	empty := newFixture(t).model("")
	press(empty, "r", "n")
	if empty.naming != nil || empty.status != "no skills" {
		t.Fatalf("empty %q", empty.status)
	}
}

func TestRefusedPushKeepsTheCommit(t *testing.T) {
	f := newFixture(t)
	m := f.model("x")
	hook := filepath.Join(f.remote, "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho refused >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	press(m, "n")
	typeKeys(m, "deploy")
	press(m, "enter")
	if !m.alarm || !strings.Contains(m.status, "push failed") {
		t.Fatalf("status = %q", m.status)
	}
	if got := f.git(f.dir, "log", "-1", "--format=%s"); got != "Add deploy" {
		t.Fatalf("local head = %q", got)
	}
	if len(f.subjects()) != 1 {
		t.Fatal("the remote took the push")
	}
	if strings.Join(m.rows, ",") != "deploy" {
		t.Fatalf("rows = %v", m.rows)
	}
	if len(f.hosts.calls) != 0 {
		t.Fatalf("a failed push refreshed %v", f.hosts.calls)
	}
	press(m, "r", "r")
	if m.note != "1 unpushed commit; left as it is" {
		t.Fatalf("note after r = %q", m.note)
	}
}

func TestDirtyWorktreeIsLeftInPlace(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("")
	other := filepath.Join(t.TempDir(), "other")
	f.git(filepath.Dir(other), "clone", "--quiet", f.remote, other)
	f.write(other, "beta/SKILL.md", "---\nname: beta\n---\n")
	f.git(other, "add", "--all")
	f.git(other, "commit", "--quiet", "-m", "Add beta")
	f.git(other, "push", "--quiet", "origin", "main")
	head := f.git(f.dir, "rev-parse", "HEAD")
	f.write(f.dir, "alpha/SKILL.md", "local edit\n")
	m = f.model("")
	if m.note != "dirty worktree; left as it is" {
		t.Fatalf("note = %q", m.note)
	}
	press(m, "r", "r")
	if m.note != "dirty worktree; left as it is" || f.git(f.dir, "rev-parse", "HEAD") != head {
		t.Fatalf("r moved main or lost the note: %q", m.note)
	}
	body, _ := os.ReadFile(m.repo.skillFile("alpha"))
	if string(body) != "local edit\n" {
		t.Fatalf("the local edit is gone: %q", body)
	}
}

func TestAnotherBranchIsReadOnly(t *testing.T) {
	f := newFixture(t, "alpha")
	f.model("")
	f.git(f.dir, "switch", "--quiet", "-c", "draft")
	m := f.model("x")
	if m.writable || m.note != "on draft, not main; left as it is" {
		t.Fatalf("writable %v note %q", m.writable, m.note)
	}
	press(m, "n")
	if m.naming != nil || !strings.HasPrefix(m.status, "writes are off") {
		t.Fatalf("n on another branch: %q", m.status)
	}
}

func TestAnotherDirectoryIsRefused(t *testing.T) {
	f := newFixture(t, "alpha")
	if err := os.MkdirAll(f.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(f.dir, "notes.txt")
	if err := os.WriteFile(keep, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := f.model("x")
	if m.broken == nil || len(m.rows) != 0 {
		t.Fatalf("broken %v rows %v", m.broken, m.rows)
	}
	press(m, "n", "d", "enter", "r")
	if m.naming != nil || m.removing != "" {
		t.Fatal("a write prompt opened")
	}
	if body, err := os.ReadFile(keep); err != nil || string(body) != "mine" {
		t.Fatalf("the directory changed: %v", err)
	}
	if !strings.Contains(m.view(), "is not the skills repository") {
		t.Fatalf("view = %q", m.view())
	}
}

func TestAnotherCloneIsRefused(t *testing.T) {
	f := newFixture(t, "alpha")
	g := newFixture(t, "beta")
	if err := os.MkdirAll(filepath.Dir(f.dir), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(filepath.Dir(f.dir), "clone", "--quiet", g.remote, f.dir)
	m := f.model("x")
	if m.broken == nil {
		t.Fatal("a clone of another remote opened")
	}
}

func TestRemoteKeyFoldsGitHubForms(t *testing.T) {
	want := remoteKey(remoteURL)
	for _, url := range []string{
		"https://github.com/ryangerardwilson/skills.git",
		"git@github.com:ryangerardwilson/skills.git",
		"ssh://git@github.com/ryangerardwilson/skills",
		"https://github.com/ryangerardwilson/skills/",
	} {
		if remoteKey(url) != want {
			t.Fatalf("%s folds to %q, want %q", url, remoteKey(url), want)
		}
	}
	if remoteKey("https://github.com/ryangerardwilson/r2d2") == want {
		t.Fatal("another repository matched")
	}
}

func TestHelpAndPipe(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"help"}, &out, &errOut, true); code != 0 || out.String() != Help {
		t.Fatalf("help: %d %q", code, out.String())
	}
	out.Reset()
	if code := run(nil, &out, &errOut, false); code != 0 || out.String() != Help {
		t.Fatalf("pipe: %d", code)
	}
	for _, word := range []string{"r2d2 skills", "~/.local/share/r2d2/skills", "vim", "main", "Public", "Private", "s3://skills/private/<name>/SKILL.md"} {
		if !strings.Contains(Help, word) {
			t.Fatalf("help does not name %q", word)
		}
	}
	out.Reset()
	if code := run([]string{"--resume", "0b6a2f4e-7c1d-4e8a-9f3b-2d5c6e7f8a9b"}, &out, &errOut, false); code != 0 {
		t.Fatalf("--resume: %d", code)
	}
	if code := run([]string{"extra"}, &out, &errOut, false); code != 2 {
		t.Fatalf("extra: %d", code)
	}
}

func TestSaveWithoutFrontmatterIsRefused(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("")
	m.openVim = func(_, path string) error {
		return os.WriteFile(path, []byte("# Deploy\n"), 0o644)
	}
	press(m, "n")
	typeKeys(m, "deploy")
	press(m, "enter")
	if !m.alarm || !strings.Contains(m.status, "YAML frontmatter") {
		t.Fatalf("status %q", m.status)
	}
	if len(f.writes) != 0 || len(f.subjects()) != 1 {
		t.Fatalf("saved without frontmatter: writes %v subjects %v", f.writes, f.subjects())
	}
}
