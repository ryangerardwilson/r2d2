package docs

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/nebula/s3"
)

// open points nebula s3 at a temp S3_ROOT, so no test reaches the live host,
// and returns a model whose first listing has arrived.
func open(t *testing.T) *model {
	t.Helper()
	t.Setenv("S3_ROOT", t.TempDir())
	t.Setenv("S3_SSH", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	m := newModel()

	m.editor = func(string) *exec.Cmd { t.Fatal("editor ran"); return nil }
	m.workbook = func(string) *exec.Cmd { t.Fatal("xl ran"); return nil }
	m.reload()
	m.settle()
	if m.failed != nil {
		t.Fatal(m.failed)
	}
	return m
}

func press(m *model, keys ...string) {
	for _, key := range keys {
		m.handleKey(key)
		m.settle()
	}
}

func put(t *testing.T, key, body string) {
	t.Helper()
	if err := putBytes(context.Background(), key, []byte(body)); err != nil {
		t.Fatal(err)
	}
}

func exists(t *testing.T, key string) bool {
	t.Helper()
	ok, err := s3.Exists(context.Background(), bucket, key)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func body(t *testing.T, key string) string {
	t.Helper()
	local := filepath.Join(t.TempDir(), "got")
	if err := s3.Get(context.Background(), bucket, key, local); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func keys(t *testing.T) []string {
	t.Helper()
	objects, err := s3.List(context.Background(), bucket, "")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, o := range objects {
		out = append(out, o.Key)
	}
	return out
}

func names(m *model) string {
	var out []string
	for _, row := range m.rows {
		name := row.Name
		if row.Dir {
			name += "/"
		}
		out = append(out, name)
	}
	return strings.Join(out, " ")
}

func TestOpenMakesTheBucket(t *testing.T) {
	open(t)
	ok, err := s3.BucketExists(context.Background(), bucket)
	if err != nil || !ok {
		t.Fatalf("bucket %v %v", ok, err)
	}
}

func TestTheFrameIsPaintedBeforeTheListing(t *testing.T) {
	t.Setenv("S3_ROOT", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	m := newModel()

	m.reload()
	if view := m.view(); !strings.Contains(view, "docs") || !strings.Contains(view, "loading") || strings.Contains(view, "no documents") {
		t.Fatalf("first frame\n%s", view)
	}
	m.settle()
	if view := m.view(); !strings.Contains(view, "no documents") {
		t.Fatalf("empty listing\n%s", view)
	}
}

func TestANameThatIsNotADocumentIsRefused(t *testing.T) {
	m := open(t)
	put(t, "notes.md", "")
	for _, name := range []string{"notes.txt", "notes", "a/b.md", "notes.md", ".md", "bad name.md"} {
		press(m, "a", name, "enter")
		if !m.alarm {
			t.Fatalf("%s was taken: %s", name, m.status)
		}
	}
	press(m, "a", "notes.md", "enter")
	if !strings.Contains(m.status, "already exists") {
		t.Fatalf("status %q", m.status)
	}
	press(m, "a", "notes.txt", "enter")
	if !strings.Contains(m.status, ".md or .xlsx") {
		t.Fatalf("status %q", m.status)
	}
	if got := keys(t); len(got) != 1 || got[0] != "notes.md" {
		t.Fatalf("keys %v", got)
	}
}

func TestCreatePutsTheDocument(t *testing.T) {
	m := open(t)
	press(m, "a", "notes.md", "enter")
	press(m, "a", "Budget.XLSX", "enter")
	if !exists(t, "notes.md") || !exists(t, "Budget.XLSX") {
		t.Fatalf("keys %v status %q", keys(t), m.status)
	}
	if names(m) != "Budget.XLSX notes.md" {
		t.Fatalf("rows %q", names(m))
	}
}

func TestDirectoryNameRules(t *testing.T) {
	m := open(t)
	for _, name := range []string{"a/b", "", "bad name", ".."} {
		press(m, "d", "enter")
		if m.field != fieldMkdir {
			t.Fatalf("d then enter did not ask for a directory")
		}
		m.input = name
		press(m, "enter")
		if !m.alarm {
			t.Fatalf("%q was taken: %s", name, m.status)
		}
	}
	press(m, "d", "t", "axes", "enter")
	if !exists(t, "taxes/.dir") || names(m) != "taxes/" {
		t.Fatalf("keys %v rows %q status %q", keys(t), names(m), m.status)
	}
}

func TestDDDeletesTheDocument(t *testing.T) {
	m := open(t)
	put(t, "notes.md", "x")
	m.reload()
	m.settle()
	press(m, "d", "d")
	if exists(t, "notes.md") || len(m.rows) != 0 {
		t.Fatalf("keys %v rows %q", keys(t), names(m))
	}
}

func TestDDRefusesADirectoryThatIsNotEmpty(t *testing.T) {
	m := open(t)
	put(t, "taxes/2026.xlsx", "")
	put(t, "taxes/.dir", "")
	m.reload()
	m.settle()
	press(m, "d", "d")
	if !m.alarm || !exists(t, "taxes/2026.xlsx") {
		t.Fatalf("status %q keys %v", m.status, keys(t))
	}
	press(m, "l", "d", "d", "h")
	if names(m) != "taxes/" {
		t.Fatalf("an emptied directory should stay: %q", names(m))
	}
	press(m, "d", "d")
	if len(keys(t)) != 0 || len(m.rows) != 0 {
		t.Fatalf("keys %v rows %q", keys(t), names(m))
	}
}

func TestRenameAndMoveChangeTheKey(t *testing.T) {
	m := open(t)
	put(t, "notes.md", "hello")
	put(t, "taxes/.dir", "")
	m.reload()
	m.settle()
	if names(m) != "taxes/ notes.md" {
		t.Fatalf("rows %q", names(m))
	}
	press(m, "j", "r")
	m.input = ""
	press(m, "plan.md", "enter")
	if exists(t, "notes.md") || body(t, "plan.md") != "hello" {
		t.Fatalf("rename keys %v status %q", keys(t), m.status)
	}
	press(m, "m", "taxes", "enter")
	if exists(t, "plan.md") || body(t, "taxes/plan.md") != "hello" {
		t.Fatalf("move keys %v status %q", keys(t), m.status)
	}
	press(m, "r")
	m.input = ""
	press(m, "tax", "enter")
	got := strings.Join(keys(t), " ")
	if got != "tax/.dir tax/plan.md" || names(m) != "tax/" {
		t.Fatalf("directory rename keys %q rows %q status %q", got, names(m), m.status)
	}
	press(m, "l", "m", "nowhere", "enter")
	if !m.alarm || !exists(t, "tax/plan.md") {
		t.Fatalf("move to a missing directory: %q", m.status)
	}
	press(m, "m", "enter")
	if !exists(t, "plan.md") || exists(t, "tax/plan.md") || !exists(t, "tax/.dir") {
		t.Fatalf("move to the root keys %v status %q", keys(t), m.status)
	}
}

func TestAMarkerIsNotADocument(t *testing.T) {
	m := open(t)
	put(t, "taxes/.dir", "")
	put(t, "photo.png", "")
	m.reload()
	m.settle()
	if names(m) != "taxes/" {
		t.Fatalf("rows %q", names(m))
	}
	press(m, "l")
	if m.prefix != "taxes" || len(m.rows) != 0 || strings.Contains(m.view(), ".dir") {
		t.Fatalf("prefix %q rows %q\n%s", m.prefix, names(m), m.view())
	}
}

func TestHAndLChangeThePrefix(t *testing.T) {
	m := open(t)
	put(t, "a/b/deep.md", "")
	put(t, "top.md", "")
	m.reload()
	m.settle()
	press(m, "h")
	if m.prefix != "" || names(m) != "a/ top.md" {
		t.Fatalf("h at the root %q %q", m.prefix, names(m))
	}
	press(m, "l", "l")
	if m.prefix != "a/b" || names(m) != "deep.md" {
		t.Fatalf("l %q %q", m.prefix, names(m))
	}
	press(m, "h")
	if m.prefix != "a" || names(m) != "b/" {
		t.Fatalf("h %q %q", m.prefix, names(m))
	}
	press(m, "left", "j", "k")
	if m.prefix != "" || m.rows[m.clamp()].Name != "a" {
		t.Fatalf("back at the root %q cursor %d", m.prefix, m.cursor)
	}
}

func TestJKWrapAndHelpStopsThem(t *testing.T) {
	m := open(t)
	put(t, "a.md", "")
	put(t, "b.md", "")
	m.reload()
	m.settle()
	press(m, "k")
	if m.cursor != 1 {
		t.Fatalf("k from the top %d", m.cursor)
	}
	press(m, "j")
	if m.cursor != 0 {
		t.Fatalf("j from the bottom %d", m.cursor)
	}
	press(m, "?", "j")
	if m.cursor != 0 || !strings.Contains(m.view(), "dd") {
		t.Fatalf("j moved under help\n%s", m.view())
	}
	press(m, "?")
	if m.help {
		t.Fatal("? did not close the shortcuts")
	}
	if !m.handleKey("q") {
		t.Fatal("q did not quit")
	}
}

func TestOpeningMarkdownRunsTheEditorAndPutsTheBytesBack(t *testing.T) {
	m := open(t)
	put(t, "notes.md", "old")
	m.reload()
	m.settle()
	var seen string
	m.editor = func(path string) *exec.Cmd {
		seen = path
		return exec.Command("sh", "-c", `printf 'new text' > "$1"`, "sh", path)
	}
	press(m, "l")
	if got := body(t, "notes.md"); got != "new text" {
		t.Fatalf("body %q status %q", got, m.status)
	}
	if !strings.HasPrefix(seen, os.TempDir()) || filepath.Base(seen) != "notes.md" {
		t.Fatalf("temp path %s", seen)
	}
	if _, err := os.Stat(seen); !os.IsNotExist(err) {
		t.Fatalf("temp file stayed: %v", err)
	}
}

func TestAFailedEditorLeavesTheDocument(t *testing.T) {
	m := open(t)
	put(t, "notes.md", "old")
	m.reload()
	m.settle()
	m.editor = func(path string) *exec.Cmd {
		return exec.Command("sh", "-c", `printf 'lost' > "$1"; exit 3`, "sh", path)
	}
	press(m, "l")
	if got := body(t, "notes.md"); got != "old" || !m.alarm || !strings.Contains(m.status, "unchanged") {
		t.Fatalf("body %q status %q", got, m.status)
	}
}

func TestAWorkbookOpensInXl(t *testing.T) {
	m := open(t)
	put(t, "Budget.xlsx", "")
	m.reload()
	m.settle()
	ran := false
	m.workbook = func(path string) *exec.Cmd {
		ran = true
		return exec.Command("true")
	}
	press(m, "l")
	if !ran || m.alarm {
		t.Fatalf("xl ran %v status %q", ran, m.status)
	}
	if cmd := workbookCommand("/tmp/x.xlsx"); len(cmd.Args) != 3 || cmd.Args[1] != "xl" || cmd.Args[2] != "/tmp/x.xlsx" {
		t.Fatalf("workbook command %v", cmd.Args)
	}
}

func TestAFailedGetCreatesNoObject(t *testing.T) {
	m := open(t)
	m.rows = []entry{{Name: "gone.md"}}
	press(m, "l")
	if !m.alarm || exists(t, "gone.md") {
		t.Fatalf("status %q keys %v", m.status, keys(t))
	}
}

func TestEditorOrder(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	if editorCommand("f").Args[0] != "vim" {
		t.Fatal("vim")
	}
	t.Setenv("EDITOR", "nano")
	if editorCommand("f").Args[0] != "nano" {
		t.Fatal("EDITOR")
	}
	t.Setenv("VISUAL", "hx")
	if editorCommand("f").Args[0] != "hx" {
		t.Fatal("VISUAL")
	}
}

func TestHelpAndArguments(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"help"}, &out, &errb, true); code != 0 || !strings.Contains(out.String(), "dd") || !strings.Contains(out.String(), ".xlsx") {
		t.Fatalf("help %d\n%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"extra"}, &out, &errb, true); code != 2 {
		t.Fatalf("extra argument %d", code)
	}
}
