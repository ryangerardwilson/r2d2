package l337screen

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/l337/memory"
)

func TestRunHelpWithoutTerminal(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"help"}, &out, &errb, false); code != 0 || !strings.Contains(out.String(), "r2d2 l337") {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errb.String())
	}
}

func TestModelLoadsEntriesAndPreview(t *testing.T) {
	home := t.TempDir()
	t.Setenv("S3_ROOT", t.TempDir())
	eng, err := memory.Open(memory.Config{
		HomeDir: home,
		DataDir: filepath.Join(home, "data"),
		DBPath:  filepath.Join(home, "data", "l337.sqlite"),
		Bucket:  "l337",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()

	if _, err := eng.Remember(context.Background(), memory.GlobalScope, "operator", "Use l337 for shared memory"); err != nil {
		t.Fatal(err)
	}
	m := newModel(eng)
	if len(m.entries) == 0 {
		t.Fatalf("expected entries after Remember")
	}
	view := m.View()
	if !strings.Contains(view, "l337 shared memory") {
		t.Fatalf("unexpected view:\n%s", view)
	}
}
