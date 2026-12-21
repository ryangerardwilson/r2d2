package skills

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	c3poskills "github.com/ryangerardwilson/c3po/skills"
	"github.com/ryangerardwilson/r2d2/internal/quitcode"
)

const (
	ownerName = "Ryan Gerard Wilson"
	ownerMail = "98247320+ryangerardwilson@users.noreply.github.com"
)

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

// store is the c3po functions the screen calls, recorded. A public call
// runs the real c3po function on the fixture's clone, which commits as the
// owner and pushes to the fixture's bare remote. A private call is served
// from f.private, one directory per skill holding its one SKILL.md, and
// refuses an agent and a second file as c3po does.
func (f *fixture) store() store {
	return store{
		save: func(r c3poskills.Request) (c3poskills.Result, error) {
			f.record("save", r)
			if r.Tier == string(tierPrivate) {
				return c3poskills.Result{}, f.privateSave(r)
			}
			return c3poskills.Save(r)
		},
		remove: func(r c3poskills.Request) (c3poskills.Result, error) {
			f.record("remove", r)
			if r.Tier == string(tierPrivate) {
				return c3poskills.Result{}, f.privateRemove(r.Name)
			}
			return c3poskills.Remove(r)
		},
		rename: func(r c3poskills.Request) (c3poskills.Result, error) {
			f.record("rename", r)
			if r.Tier == string(tierPrivate) {
				return c3poskills.Result{}, f.privateRename(r.Name, r.To)
			}
			return c3poskills.Rename(r)
		},
		get: func(r c3poskills.Request) (c3poskills.Result, error) {
			f.reads = append(f.reads, "get "+r.Name)
			if err := f.privateCheck(); err != nil {
				return c3poskills.Result{}, err
			}
			body, err := os.ReadFile(filepath.Join(f.private, r.Name, "SKILL.md"))
			if err != nil {
				return c3poskills.Result{}, errors.New("there is no private skill " + r.Name)
			}
			return c3poskills.Result{}, os.WriteFile(r.Path, body, 0o644)
		},
		list: func(r c3poskills.Request) ([]string, error) {
			f.reads = append(f.reads, "list")
			if err := f.privateCheck(); err != nil {
				return nil, err
			}
			return f.privateNames(), nil
		},
		promote: func(r c3poskills.Request, diff io.Writer) (c3poskills.Result, error) {
			f.record("promote", r)
			return c3poskills.Promote(r, diff)
		},
		sync: func(r c3poskills.Request) error {
			f.reads = append(f.reads, "sync --repo "+r.Repo)
			return f.syncErr
		},
	}
}

// record logs one c3po write the screen asked for, with its flags.
func (f *fixture) record(command string, r c3poskills.Request) {
	line := "skills " + command
	if r.Tier != "" {
		line += " --tier " + r.Tier
	}
	if command == "rename" {
		line += " --from " + r.Name + " --to " + r.To
	} else {
		line += " --name " + r.Name
	}
	if r.Path != "" {
		line += " --path " + r.Path
	}
	if r.Repo != "" {
		line += " --repo " + r.Repo
	}
	if r.Apply {
		line += " --apply"
	}
	f.writes = append(f.writes, line+" actor="+os.Getenv("C3PO_ACTOR"))
}

func (f *fixture) privateCheck() error {
	if os.Getenv("C3PO_ACTOR") == "agent" {
		return c3poskills.ErrAgent
	}
	return nil
}

func (f *fixture) privateSave(r c3poskills.Request) error {
	if err := f.privateCheck(); err != nil {
		return err
	}
	entries, err := os.ReadDir(r.Path)
	if err != nil {
		return err
	}
	if len(entries) != 1 || entries[0].Name() != "SKILL.md" {
		return fmt.Errorf("a private skill is one file, SKILL.md; %s holds %d entries", r.Path, len(entries))
	}
	body, err := os.ReadFile(filepath.Join(r.Path, "SKILL.md"))
	if err != nil {
		return err
	}
	writeFile(f.t, filepath.Join(f.private, r.Name, "SKILL.md"), string(body))
	return nil
}

func (f *fixture) privateRemove(name string) error {
	if err := f.privateCheck(); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(f.private, name)); err != nil {
		return errors.New("there is no private skill " + name)
	}
	return os.RemoveAll(filepath.Join(f.private, name))
}

func (f *fixture) privateRename(from, to string) error {
	if err := f.privateCheck(); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(f.private, to)); err == nil {
		return errors.New(to + " already exists")
	}
	return os.Rename(filepath.Join(f.private, from), filepath.Join(f.private, to))
}

func (f *fixture) privateNames() []string {
	entries, _ := os.ReadDir(f.private)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// privateSkill puts a skill in the fake private store.
func (f *fixture) privateSkill(name, body string) {
	f.t.Helper()
	if !strings.HasPrefix(body, "---\n") {
		body = "---\nname: " + name + "\ndescription: d\n---\n" + body
	}
	writeFile(f.t, filepath.Join(f.private, name, "SKILL.md"), body)
}

func (f *fixture) privateBody(name string) string {
	body, err := os.ReadFile(filepath.Join(f.private, name, "SKILL.md"))
	if err != nil {
		return ""
	}
	return string(body)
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
	if len(f.writes) != 4 {
		t.Fatalf("writes = %q", f.writes)
	}
	add := f.draftPath(f.writes[0], "deploy")
	update := f.draftPath(f.writes[1], "deploy")
	want := []string{
		"skills save --tier public --name deploy --path " + add + " --repo " + f.dir + " actor=",
		"skills save --tier public --name deploy --path " + update + " --repo " + f.dir + " actor=",
		"skills rename --tier public --from alpha --to beta --repo " + f.dir + " actor=",
		"skills remove --tier public --name deploy --repo " + f.dir + " actor=",
	}
	if !reflect.DeepEqual(f.writes, want) {
		t.Fatalf("writes =\n%s\nwant\n%s", strings.Join(f.writes, "\n"), strings.Join(want, "\n"))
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

// r2d2 skills opens on Public and Private. j and k move, enter and l open
// a list, h in a list comes back, h on the menu leaves, and q quits r2d2
// from either.
func TestTheMenuOpensPublicAndPrivate(t *testing.T) {
	f := newFixture(t, "alpha")
	f.privateSkill("notes", "n\n")
	u := newMenu(f.model(""), f.list(tierPrivate, ""))
	view := u.view()
	if !strings.Contains(view, "> Public") || !strings.Contains(view, "  Private") {
		t.Fatalf("menu = %q", view)
	}
	if strings.Contains(view, "enter") {
		t.Fatal("shortcuts before ?")
	}
	u.handleKey("?")
	if !strings.Contains(u.view(), "enter  open") {
		t.Fatalf("? = %q", u.view())
	}
	u.handleKey("?")
	u.handleKey("enter")
	if u.open == nil || u.open.tier != tierPublic || !strings.Contains(u.view(), "public skills") || !strings.Contains(u.view(), "alpha") {
		t.Fatalf("enter on Public = %q", u.view())
	}
	if u.handleKey("h") || u.open != nil {
		t.Fatal("h in Public did not come back to the menu")
	}
	u.handleKey("j")
	u.handleKey("l")
	if u.open == nil || u.open.tier != tierPrivate || !strings.Contains(u.view(), "private skills") || !strings.Contains(u.view(), "notes") {
		t.Fatalf("l on Private = %q", u.view())
	}
	if !u.handleKey("q") || u.exit != quitcode.App {
		t.Fatal("q in Private did not quit")
	}
	u = newMenu(f.model(""), f.list(tierPrivate, ""))
	u.handleKey("k")
	if u.cursor != 1 {
		t.Fatalf("k from Public = %d", u.cursor)
	}
	if !u.handleKey("h") || u.exit != 0 {
		t.Fatal("h on the menu did not go back")
	}
	u = newMenu(f.model(""), f.list(tierPrivate, ""))
	if !u.handleKey("q") || u.exit != quitcode.App {
		t.Fatal("q on the menu did not quit")
	}
}

// Public lists and writes only public skills: n has no private tier, p
// does nothing, and the rows carry no tier.
func TestPublicOffersNoPrivateTier(t *testing.T) {
	f := newFixture(t, "alpha")
	f.privateSkill("notes", "n\n")
	m := f.model("")
	if strings.Contains(m.view(), "notes") || strings.Contains(m.view(), "private") {
		t.Fatalf("public view = %q", m.view())
	}
	press(m, "n", "tab")
	if m.namePrefix() != "new skill: " || *m.naming != "" {
		t.Fatalf("tab in n: %q %q", m.namePrefix(), *m.naming)
	}
	press(m, "esc", "p")
	if m.naming != nil || m.promote != "" || len(f.writes) != 0 {
		t.Fatalf("p in Public: naming %v promote %q writes %v", m.naming, m.promote, f.writes)
	}
	press(m, "?")
	if strings.Contains(m.view(), "promote") || strings.Contains(m.view(), "tab") {
		t.Fatalf("public shortcuts = %q", m.view())
	}
}

// Private creates, edits, renames, and deletes one SKILL.md through c3po,
// and the list reloads after each. Nothing is committed, pushed, or
// installed.
func TestPrivateWritesGoThroughC3PO(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.list(tierPrivate, "Our client runbook.\n")
	head := f.git(f.dir, "rev-parse", "HEAD")
	if len(m.rows) != 0 || !strings.Contains(m.view(), "no skills") {
		t.Fatalf("rows %v", m.rows)
	}
	press(m, "n")
	if m.namePrefix() != "new private skill: " {
		t.Fatalf("prompt %q", m.namePrefix())
	}
	typeKeys(m, "notes")
	press(m, "enter")
	body := strings.Replace(skillScaffold("notes"), "\ndescription:\n", "\ndescription: d\n", 1) + "Our client runbook.\n"
	if m.alarm || strings.Join(m.rows, ",") != "notes" || f.privateBody("notes") != body {
		t.Fatalf("status %q rows %v body %q", m.status, m.rows, f.privateBody("notes"))
	}
	press(m, "enter")
	body += "Our client runbook.\n"
	if f.privateBody("notes") != body {
		t.Fatalf("edit saved %q", f.privateBody("notes"))
	}
	press(m, "r", "n")
	for range "notes" {
		press(m, "backspace")
	}
	typeKeys(m, "runbook")
	press(m, "enter")
	if m.alarm || strings.Join(m.rows, ",") != "runbook" {
		t.Fatalf("rename: status %q rows %v", m.status, m.rows)
	}
	press(m, "d", "n")
	if f.privateBody("runbook") == "" {
		t.Fatal("d n removed the skill")
	}
	press(m, "d", "y")
	if m.alarm || len(m.rows) != 0 || len(f.privateNames()) != 0 {
		t.Fatalf("remove: status %q rows %v", m.status, m.rows)
	}
	if len(f.writes) != 4 {
		t.Fatalf("writes = %q", f.writes)
	}
	add := f.draftPath(f.writes[0], "notes")
	update := f.draftPath(f.writes[1], "notes")
	want := []string{
		"skills save --tier private --name notes --path " + add + " actor=",
		"skills save --tier private --name notes --path " + update + " actor=",
		"skills rename --tier private --from notes --to runbook actor=",
		"skills remove --tier private --name runbook actor=",
	}
	if !reflect.DeepEqual(f.writes, want) {
		t.Fatalf("writes =\n%s\nwant\n%s", strings.Join(f.writes, "\n"), strings.Join(want, "\n"))
	}
	if f.git(f.dir, "rev-parse", "HEAD") != head || len(f.subjects()) != 1 || len(f.hosts.calls) != 0 {
		t.Fatalf("a commit, push, or install was made: %v %v", f.subjects(), f.hosts.calls)
	}
	if status := f.git(f.dir, "status", "--porcelain", "--untracked-files=all"); status != "" {
		t.Fatalf("working copy changed: %q", status)
	}
	if drafts := f.drafts(); len(drafts) != 0 {
		t.Fatalf("drafts left: %v", drafts)
	}
}

// A refused private save keeps the draft and says where it is.
func TestARefusedPrivateSaveKeepsTheDraft(t *testing.T) {
	f := newFixture(t)
	m := f.list(tierPrivate, "x\n")
	m.openVim = func(_, path string) error {
		writeFile(t, filepath.Join(filepath.Dir(path), "extra.md"), "e\n")
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		filled := strings.Replace(string(body), "\ndescription:\n", "\ndescription: d\n", 1)
		if err := os.WriteFile(path, []byte(filled), 0o644); err != nil {
			return err
		}
		return appendText(path, "x\n")
	}
	press(m, "n")
	typeKeys(m, "notes")
	press(m, "enter")
	draft := f.draftPath(f.writes[0], "notes")
	if !m.alarm || !strings.Contains(m.status, "a private skill is one file") || !strings.HasSuffix(m.status, "draft kept at "+draft) {
		t.Fatalf("status = %q", m.status)
	}
	if len(f.privateNames()) != 0 {
		t.Fatalf("store %v", f.privateNames())
	}
}

// A name lives in one tier: neither list creates or renames onto a name
// the other holds.
func TestANameLivesInOneTier(t *testing.T) {
	f := newFixture(t, "alpha")
	f.privateSkill("notes", "n\n")
	opened := false
	open := func(string, string) error { opened = true; return nil }
	private := f.list(tierPrivate, "x")
	private.openVim = open
	press(private, "n")
	typeKeys(private, "alpha")
	press(private, "enter")
	if private.naming == nil || !private.alarm || private.status != "alpha is a public skill; a private skill cannot take its name" {
		t.Fatalf("private n alpha: %q", private.status)
	}
	press(private, "esc", "r", "n")
	for range "notes" {
		press(private, "backspace")
	}
	typeKeys(private, "alpha")
	press(private, "enter")
	if private.naming == nil || private.status != "alpha is a public skill; a private skill cannot take its name" {
		t.Fatalf("private rn alpha: %q", private.status)
	}
	public := f.model("x")
	public.openVim = open
	press(public, "n")
	typeKeys(public, "notes")
	press(public, "enter")
	if public.naming == nil || !public.alarm || public.status != "notes is a private skill; a public skill cannot take its name" {
		t.Fatalf("public n notes: %q", public.status)
	}
	press(public, "esc", "r", "n")
	for range "alpha" {
		press(public, "backspace")
	}
	typeKeys(public, "notes")
	press(public, "enter")
	if public.naming == nil || public.status != "notes is a private skill; a public skill cannot take its name" {
		t.Fatalf("public rn notes: %q", public.status)
	}
	if opened || len(f.writes) != 0 || len(f.drafts()) != 0 {
		t.Fatalf("vim %v writes %v drafts %v", opened, f.writes, f.drafts())
	}
}

// p on the private list shows the diff c3po prints and writes nothing
// until y. y publishes, installs the pushed commit, and removes the
// private copy.
func TestPromoteShowsTheDiffFirst(t *testing.T) {
	f := newFixture(t, "alpha")
	f.privateSkill("notes", "Keep notes.\n")
	m := f.list(tierPrivate, "")
	press(m, "p")
	if len(f.writes) != 1 || !strings.HasPrefix(f.writes[0], "skills promote --name notes --path ") ||
		!strings.HasSuffix(f.writes[0], " --repo "+f.dir+" actor=") {
		t.Fatalf("writes = %q", f.writes)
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
	if len(f.writes) != 3 || !strings.HasSuffix(f.writes[1], " --repo "+f.dir+" --apply actor=") ||
		f.writes[2] != "skills remove --tier private --name notes actor=" {
		t.Fatalf("writes = %q", f.writes)
	}
	if f.subjects()[0] != "Promote notes" || m.promote != "" {
		t.Fatalf("remote %v promote %q", f.subjects(), m.promote)
	}
	if m.alarm || !strings.HasPrefix(m.status, "pushed Promote notes") || len(m.rows) != 0 || len(f.privateNames()) != 0 {
		t.Fatalf("status %q rows %v store %v", m.status, m.rows, f.privateNames())
	}
	if body, _ := os.ReadFile(m.repo.skillFile("notes")); string(body) != "---\nname: notes\ndescription: d\n---\nKeep notes.\n" {
		t.Fatalf("public notes = %q", body)
	}
	if drafts := f.drafts(); len(drafts) != 0 {
		t.Fatalf("drafts left: %v", drafts)
	}
}

func TestDecliningPromotionWritesNothing(t *testing.T) {
	f := newFixture(t, "alpha")
	f.privateSkill("notes", strings.Repeat("line\n", 40))
	m := f.list(tierPrivate, "")
	m.height = 10
	press(m, "p")
	if !strings.Contains(m.view(), "j/k scroll, 1-6 of ") {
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
	if len(f.writes) != 1 || strings.Contains(f.writes[0], "--apply") {
		t.Fatalf("writes = %q", f.writes)
	}
	if len(f.subjects()) != 1 || len(f.hosts.calls) != 0 || len(f.drafts()) != 0 {
		t.Fatalf("a commit, push, or draft was left: %v %v", f.subjects(), f.drafts())
	}
	if f.privateBody("notes") == "" {
		t.Fatal("notes left the private tier")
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
	press(m, "g", "enter")
	press(m, "d", "y")
	if len(f.writes) != 2 {
		t.Fatalf("writes = %q", f.writes)
	}
	for _, call := range f.writes {
		if !strings.HasPrefix(call, "skills ") || !strings.HasSuffix(call, " actor=agent") {
			t.Fatalf("call %q", call)
		}
	}
	if !m.alarm || !strings.Contains(m.status, "an agent cannot write a skill") {
		t.Fatalf("status = %q", m.status)
	}
	after, _ := os.ReadFile(m.repo.skillFile("alpha"))
	if string(after) != string(before) || f.git(f.dir, "rev-parse", "HEAD") != head || len(f.subjects()) != 1 {
		t.Fatalf("a skill changed: %q %v", after, f.subjects())
	}
	press(m, "n")
	typeKeys(m, "deploy")
	press(m, "enter")
	if !m.alarm || !strings.Contains(m.status, "an agent cannot write a skill") {
		t.Fatalf("n as an agent: %q", m.status)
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
}

// The screen's store is the exported c3po functions.
func TestTheStoreIsC3PO(t *testing.T) {
	t.Setenv("C3PO_ACTOR", "")
	s := c3poStore()
	if s.save == nil || s.remove == nil || s.rename == nil || s.get == nil || s.list == nil || s.promote == nil || s.sync == nil {
		t.Fatal("a c3po function is missing")
	}
	if _, err := s.list(c3poskills.Request{Tier: string(tierPublic)}); !errors.Is(err, c3poskills.ErrPrivateOnly) {
		t.Fatalf("list public: %v", err)
	}
}

// Opening a list asks c3po to publish the discovery copies. A sync failure
// is shown, and the list still opens.
func TestOpeningAListSyncsDiscoveryCopies(t *testing.T) {
	f := newFixture(t, "alpha")
	m := f.model("")
	if len(m.rows) != 1 || m.rows[0] != "alpha" {
		t.Fatalf("rows %v", m.rows)
	}
	if len(f.reads) == 0 || f.reads[len(f.reads)-1] != "sync --repo "+f.dir {
		t.Fatalf("reads %q", f.reads)
	}
	f.syncErr = errors.New("agents folder refused")
	m = f.model("")
	if !m.alarm || m.status != "discovery sync failed: agents folder refused" {
		t.Fatalf("status %q", m.status)
	}
	if len(m.rows) != 1 || m.rows[0] != "alpha" {
		t.Fatalf("rows after a failed sync %v", m.rows)
	}
}
