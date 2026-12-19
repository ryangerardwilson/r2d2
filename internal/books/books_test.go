package books

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func open(t *testing.T) *model {
	t.Helper()
	t.Setenv("S3_ROOT", t.TempDir())
	t.Setenv("S3_SSH", "")
	m := newModel()
	m.viewer = func(string) *exec.Cmd { t.Fatal("viewer ran"); return nil }
	m.reload()
	m.settle()
	if m.failed != nil {
		t.Fatal(m.failed)
	}
	return m
}

func (m *model) settle() {
	l := <-m.lists
	m.listed(l)
}

func TestBooksListsAPDFFromTheBucket(t *testing.T) {
	m := open(t)
	src := filepath.Join(t.TempDir(), "mere.pdf")
	if err := os.WriteFile(src, []byte("%PDF"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.store.ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := putFile(src, "mere.pdf"); err != nil {
		t.Fatal(err)
	}
	m.reload()
	m.settle()
	if len(m.rows) != 1 || m.rows[0].Name != "mere.pdf" {
		t.Fatalf("rows %+v", m.rows)
	}
	if !strings.Contains(m.view(), "mere.pdf") {
		t.Fatalf("view %s", m.view())
	}
}

func TestBooksHelpDoesNotNeedATerminal(t *testing.T) {
	var out, errb strings.Builder
	if code := run([]string{"help"}, &out, &errb, false); code != 0 || !strings.Contains(out.String(), "r2d2 books") {
		t.Fatalf("%d %s %s", code, out.String(), errb.String())
	}
}
