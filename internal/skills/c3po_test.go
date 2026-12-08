package skills

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	// fakeLogEnv names the file each fake c3po call appends a line to.
	fakeLogEnv = "R2D2_FAKE_C3PO_LOG"
	// fakePrivateEnv names the directory the fake keeps private skills in.
	fakePrivateEnv = "R2D2_FAKE_C3PO_PRIVATE"
	ownerName      = "Ryan Gerard Wilson"
	ownerMail      = "98247320+ryangerardwilson@users.noreply.github.com"
)

// TestMain runs the fake c3po when this test binary is started as c3po.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == "c3po" {
		os.Exit(fakeC3PO(os.Args[1:]))
	}
	os.Exit(m.Run())
}

// installFakeC3PO puts this test binary on PATH as c3po and returns the
// call log and the private skill directory it uses. The operator is not
// an agent unless a test says so.
func installFakeC3PO(t *testing.T) (string, string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.Symlink(self, filepath.Join(bin, "c3po")); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	log, private := filepath.Join(root, "calls"), filepath.Join(root, "private")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(fakeLogEnv, log)
	t.Setenv(fakePrivateEnv, private)
	t.Setenv("C3PO_ACTOR", "")
	return log, private
}

// ownerGit runs git as the owner, the way c3po commits a public skill.
func ownerGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0",
		"GIT_AUTHOR_NAME="+ownerName, "GIT_AUTHOR_EMAIL="+ownerMail,
		"GIT_COMMITTER_NAME="+ownerName, "GIT_COMMITTER_EMAIL="+ownerMail)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, fmt.Errorf("git %s: %s", args[0], lastLine(text+"\n"+err.Error()))
	}
	return text, nil
}

// fakeArgs are the flags of a c3po skills command.
type fakeArgs struct {
	tier, name, path, repo, from, to string
	apply                            bool
}

// fakeC3PO stands in for c3po skills. It refuses an agent and the private
// tier with exit 2 and writes nothing, and otherwise commits only the
// skill's paths as the owner and pushes main.
func fakeC3PO(args []string) int {
	actor := os.Getenv("C3PO_ACTOR")
	if file, err := os.OpenFile(os.Getenv(fakeLogEnv), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintf(file, "%s actor=%s\n", strings.Join(args, " "), actor)
		file.Close()
	}
	if len(args) < 2 || args[0] != "skills" {
		fmt.Fprintln(os.Stderr, "c3po: unknown command")
		return 2
	}
	var a fakeArgs
	flags := flag.NewFlagSet("c3po skills", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	for name, into := range map[string]*string{"tier": &a.tier, "name": &a.name, "path": &a.path, "repo": &a.repo, "from": &a.from, "to": &a.to} {
		flags.StringVar(into, name, "", "")
	}
	flags.BoolVar(&a.apply, "apply", false, "")
	if err := flags.Parse(args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "c3po skills: "+err.Error())
		return 2
	}
	switch {
	case actor == "agent":
		fmt.Fprintln(os.Stderr, "c3po skills: an agent may not write a skill; nothing was written")
		return 2
	case a.tier == string(tierPrivate):
		fmt.Fprintln(os.Stderr, "c3po skills: the private skill store is not chosen; nothing was written")
		return 2
	}
	if err := fakeSkillCommand(args[1], a); err != nil {
		fmt.Fprintln(os.Stderr, "c3po skills: "+err.Error())
		return 1
	}
	return 0
}

func fakeSkillCommand(command string, a fakeArgs) error {
	rel := func(name string) string { return skillRoot + "/" + name }
	dir := func(name string) string { return filepath.Join(a.repo, skillRoot, name) }
	switch command {
	case "save":
		message := "Add " + a.name
		if _, err := os.Stat(dir(a.name)); err == nil {
			message = "Update " + a.name
		}
		if err := copyTree(a.path, dir(a.name)); err != nil {
			return err
		}
		return fakePublish(a.repo, message, rel(a.name))
	case "remove":
		if err := os.RemoveAll(dir(a.name)); err != nil {
			return err
		}
		return fakePublish(a.repo, "Remove "+a.name, rel(a.name))
	case "rename":
		if err := os.Rename(dir(a.from), dir(a.to)); err != nil {
			return err
		}
		return fakePublish(a.repo, "Rename "+a.from+" to "+a.to, rel(a.from), rel(a.to))
	case "promote":
		return fakePromote(a, dir(a.name), rel(a.name))
	}
	return errors.New("unknown command " + command)
}

// fakePromote prints the diff of a private skill becoming public, and only
// with --apply writes it to the checkout and takes it out of the private store.
func fakePromote(a fakeArgs, dir, rel string) error {
	private := filepath.Join(os.Getenv(fakePrivateEnv), a.name)
	body, err := os.ReadFile(filepath.Join(private, "SKILL.md"))
	if err != nil {
		return errors.New("no private skill named " + a.name)
	}
	if !a.apply {
		fmt.Printf("--- /dev/null\n+++ b/%s/SKILL.md\n", rel)
		for _, line := range strings.Split(strings.TrimSuffix(string(body), "\n"), "\n") {
			fmt.Println("+" + line)
		}
		return nil
	}
	if err := copyTree(private, dir); err != nil {
		return err
	}
	if err := fakePublish(a.repo, "Promote "+a.name, rel); err != nil {
		return err
	}
	return os.RemoveAll(private)
}

// fakePublish commits only paths and pushes main without force. With
// nothing staged it commits and pushes nothing.
func fakePublish(checkout, message string, paths ...string) error {
	ctx := context.Background()
	if _, err := ownerGit(ctx, checkout, append([]string{"add", "--all", "--"}, paths...)...); err != nil {
		return err
	}
	status, err := ownerGit(ctx, checkout, append([]string{"status", "--porcelain", "--"}, paths...)...)
	if err != nil {
		return err
	}
	if status == "" {
		fmt.Println("nothing to commit")
		return nil
	}
	if _, err := ownerGit(ctx, checkout, append([]string{"commit", "--quiet", "-m", message, "--"}, paths...)...); err != nil {
		return err
	}
	if _, err := ownerGit(ctx, checkout, "push", "--quiet", "origin", "refs/heads/main:refs/heads/main"); err != nil {
		return fmt.Errorf("push failed: %w", err)
	}
	return nil
}

// calls are the fake c3po calls so far, one line each.
func (f *fixture) calls() []string {
	body, err := os.ReadFile(f.log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(body), "\n"), "\n")
}

// drafts are the draft directories left under the stage root.
func (f *fixture) drafts() []string {
	entries, err := os.ReadDir(f.stage)
	if err != nil {
		f.t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// draftPath is the --path of a save call. It must be a draft under the
// stage root, never the checkout.
func (f *fixture) draftPath(call, name string) string {
	f.t.Helper()
	fields := strings.Fields(call)
	for i, field := range fields {
		if field == "--path" && i+1 < len(fields) {
			path := fields[i+1]
			if !strings.HasPrefix(path, f.stage+string(os.PathSeparator)) || filepath.Base(path) != name {
				f.t.Fatalf("save path %q is not a draft of %s under %s", path, name, f.stage)
			}
			return path
		}
	}
	f.t.Fatalf("no --path in %q", call)
	return ""
}

func TestWritesGoThroughC3PO(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("\nUse it to deploy.\n")
	f.gitCalls = nil
	addSkill(m, "deploy")
	press(m, "enter")
	press(m, "g", "r", "n")
	for range "alpha" {
		press(m, "backspace")
	}
	typeKeys(m, "beta")
	press(m, "enter")
	press(m, "j", "d", "y")
	if m.alarm {
		t.Fatalf("status %q", m.status)
	}
	calls := f.calls()
	if len(calls) != 4 {
		t.Fatalf("calls = %q", calls)
	}
	add := f.draftPath(calls[0], "deploy")
	update := f.draftPath(calls[1], "deploy")
	want := []string{
		"skills save --tier public --name deploy --path " + add + " --repo " + f.dir + " actor=",
		"skills save --tier public --name deploy --path " + update + " --repo " + f.dir + " actor=",
		"skills rename --tier public --from alpha --to beta --repo " + f.dir + " actor=",
		"skills remove --tier public --name deploy --repo " + f.dir + " actor=",
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls =\n%s\nwant\n%s", strings.Join(calls, "\n"), strings.Join(want, "\n"))
	}
	if got := strings.Join(f.subjects()[:4], ","); got != "Remove deploy,Rename alpha to beta,Update deploy,Add deploy" {
		t.Fatalf("remote = %q", got)
	}
	for _, call := range f.gitCalls {
		switch call {
		case "add", "commit", "push", "mv", "rm", "reset", "stash", "checkout", "switch":
			t.Fatalf("r2d2 ran git %s for a write: %v", call, f.gitCalls)
		}
	}
	if drafts := f.drafts(); len(drafts) != 0 {
		t.Fatalf("drafts left after saves: %v", drafts)
	}
	if strings.Join(m.rows, ",") != "beta" {
		t.Fatalf("rows = %v", m.rows)
	}
}

func TestTierIsShownAndSet(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("")
	if !strings.Contains(m.view(), "alpha"+styleReset+"  "+styleMuted+"public") {
		t.Fatalf("the row does not show its tier: %q", m.view())
	}
	press(m, "n")
	if m.newTier != tierPublic || m.namePrefix() != "new skill: " {
		t.Fatalf("n starts %q %q", m.newTier, m.namePrefix())
	}
	press(m, "tab")
	typeKeys(m, "ab")
	_, col := m.blockCursor()
	if m.newTier != tierPrivate || col != len("new private skill: ab")+1 {
		t.Fatalf("tab: tier %q col %d", m.newTier, col)
	}
	press(m, "tab")
	if m.newTier != tierPublic || m.namePrefix() != "new skill: " || *m.naming != "ab" {
		t.Fatalf("a second tab: %q %q", m.newTier, m.namePrefix())
	}
	press(m, "esc", "r", "n", "tab")
	if *m.naming != "alpha" || m.namePrefix() != "rename alpha: " {
		t.Fatalf("tab in rename: %q %q", *m.naming, m.namePrefix())
	}
	if decodeKey([]byte{'\t'}) != "tab" {
		t.Fatal("the terminal does not read tab")
	}
}

func TestPrivateSaveWritesNothing(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("Our client runbook.\n")
	head := f.git(f.dir, "rev-parse", "HEAD")
	press(m, "n", "tab")
	typeKeys(m, "notes")
	press(m, "enter")
	calls := f.calls()
	if len(calls) != 1 || !strings.HasPrefix(calls[0], "skills save --tier private --name notes --path ") {
		t.Fatalf("calls = %q", calls)
	}
	draft := f.draftPath(calls[0], "notes")
	if !m.alarm || !strings.Contains(m.status, "the private skill store is not chosen") || !strings.HasSuffix(m.status, "draft kept at "+draft) {
		t.Fatalf("status = %q", m.status)
	}
	if body, err := os.ReadFile(filepath.Join(draft, "SKILL.md")); err != nil || string(body) != "Our client runbook.\n" {
		t.Fatalf("draft %q %v", body, err)
	}
	if _, err := os.Lstat(m.repo.skillDir("notes")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("notes reached the working copy: %v", err)
	}
	if status := f.git(f.dir, "status", "--porcelain", "--untracked-files=all"); status != "" {
		t.Fatalf("working copy changed: %q", status)
	}
	if f.git(f.dir, "rev-parse", "HEAD") != head || len(f.subjects()) != 1 {
		t.Fatalf("a commit or push was made: %v", f.subjects())
	}
	if len(f.hosts.calls) != 0 || strings.Join(m.rows, ",") != "alpha" {
		t.Fatalf("hosts %v rows %v", f.hosts.calls, m.rows)
	}
}

func TestPrivateNameCannotShadowPublic(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("x")
	opened := false
	m.openVim = func(string, string) error { opened = true; return nil }
	press(m, "n", "tab")
	typeKeys(m, "alpha")
	press(m, "enter")
	if m.naming == nil || !m.alarm || m.status != "alpha is a public skill; a private skill cannot take its name" {
		t.Fatalf("naming %v status %q", m.naming, m.status)
	}
	press(m, "esc", "p")
	typeKeys(m, "alpha")
	press(m, "enter")
	if m.naming == nil || m.status != "alpha is already a public skill" {
		t.Fatalf("promote alpha: %q", m.status)
	}
	if opened || len(f.calls()) != 0 || len(f.drafts()) != 0 {
		t.Fatalf("vim %v calls %v drafts %v", opened, f.calls(), f.drafts())
	}
}

// privateSkill puts a skill in the fake c3po's private store.
func (f *fixture) privateSkill(name, body string) {
	f.t.Helper()
	writeFile(f.t, filepath.Join(f.private, name, "SKILL.md"), body)
}

func TestPromoteShowsTheDiffFirst(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("")
	f.privateSkill("notes", "Keep notes.\n")
	press(m, "p")
	if m.namePrefix() != "promote private skill: " {
		t.Fatalf("prompt %q", m.namePrefix())
	}
	typeKeys(m, "notes")
	press(m, "enter")
	if got := f.calls(); len(got) != 1 || got[0] != "skills promote --name notes --repo "+f.dir+" actor=" {
		t.Fatalf("calls = %q", got)
	}
	view := m.view()
	for _, want := range []string{"promote notes", "+Keep notes.", "promote notes to public? y/n"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view does not show %q: %q", want, view)
		}
	}
	if len(f.subjects()) != 1 || len(f.hosts.calls) != 0 {
		t.Fatalf("written before the operator confirmed: %v", f.subjects())
	}
	if _, err := os.Lstat(m.repo.skillDir("notes")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("notes reached the working copy before y")
	}
	press(m, "y")
	if got := f.calls(); len(got) != 2 || got[1] != "skills promote --name notes --repo "+f.dir+" --apply actor=" {
		t.Fatalf("calls = %q", got)
	}
	if f.subjects()[0] != "Promote notes" || m.promote != "" {
		t.Fatalf("remote %v promote %q", f.subjects(), m.promote)
	}
	if m.alarm || !strings.HasPrefix(m.status, "pushed Promote notes") || strings.Join(m.rows, ",") != "alpha,notes" {
		t.Fatalf("status %q rows %v", m.status, m.rows)
	}
}

func TestDecliningPromotionWritesNothing(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("")
	f.privateSkill("notes", strings.Repeat("line\n", 40))
	m.height = 10
	press(m, "p")
	typeKeys(m, "notes")
	press(m, "enter")
	if !strings.Contains(m.view(), "j/k scroll, 1-6 of 42") {
		t.Fatalf("view = %q", m.view())
	}
	press(m, "j", "j", "k")
	if m.diffTop != 1 {
		t.Fatalf("diffTop = %d", m.diffTop)
	}
	press(m, "n")
	if m.promote != "" || m.status != "kept notes private; nothing written" {
		t.Fatalf("promote %q status %q", m.promote, m.status)
	}
	if got := f.calls(); len(got) != 1 || strings.Contains(got[0], "--apply") {
		t.Fatalf("calls = %q", got)
	}
	if len(f.subjects()) != 1 || len(f.hosts.calls) != 0 {
		t.Fatalf("a commit or push was made: %v", f.subjects())
	}
	if _, err := os.Stat(filepath.Join(f.private, "notes", "SKILL.md")); err != nil {
		t.Fatalf("notes left the private tier: %v", err)
	}
	press(m, "p")
	typeKeys(m, "nope")
	press(m, "enter")
	if !m.alarm || m.status != "promote nope failed: c3po skills: no private skill named nope" || m.promote != "" {
		t.Fatalf("missing private skill: %q", m.status)
	}
}

func TestAgentCallerIsRefused(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("Added by an agent.\n")
	head := f.git(f.dir, "rev-parse", "HEAD")
	before, err := os.ReadFile(m.repo.skillFile("alpha"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("C3PO_ACTOR", "agent")
	addSkill(m, "deploy")
	press(m, "g", "enter")
	press(m, "d", "y")
	calls := f.calls()
	if len(calls) != 3 {
		t.Fatalf("calls = %q", calls)
	}
	for _, call := range calls {
		if !strings.HasPrefix(call, "skills ") || !strings.HasSuffix(call, " actor=agent") {
			t.Fatalf("call %q", call)
		}
	}
	if !m.alarm || !strings.Contains(m.status, "an agent may not write a skill") {
		t.Fatalf("status = %q", m.status)
	}
	after, _ := os.ReadFile(m.repo.skillFile("alpha"))
	if string(after) != string(before) || f.git(f.dir, "rev-parse", "HEAD") != head || len(f.subjects()) != 1 {
		t.Fatalf("a skill changed: %q %v", after, f.subjects())
	}
	if _, err := os.Lstat(m.repo.skillDir("deploy")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("deploy reached the working copy")
	}
	if len(f.hosts.calls) != 0 {
		t.Fatalf("hosts ran: %v", f.hosts.calls)
	}
}

func TestTheScreenStartsNoAgent(t *testing.T) {
	for _, h := range hostsFor("/home/u", "/home/u/.claude") {
		for _, step := range h.steps {
			if len(step) < 2 || step[1] != "plugin" {
				t.Fatalf("%s runs %v, not a plugin command", h.name, step)
			}
		}
	}
	for _, args := range [][]string{
		saveArgs(tierPublic, "a", "/d", "/r"), removeArgs("a", "/r"),
		renameArgs("a", "b", "/r"), promoteArgs("a", "/r", true),
	} {
		if args[0] != "skills" {
			t.Fatalf("c3po %v is not a skills command", args)
		}
	}
}

func TestRunC3PONamesAMissingCommand(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := runC3PO(context.Background(), "skills", "save"); err == nil || err.Error() != "c3po is not on PATH" {
		t.Fatalf("err = %v", err)
	}
}
