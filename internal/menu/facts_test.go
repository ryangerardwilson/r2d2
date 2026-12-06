package menu

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/r2d2/internal/version"
)

// fakeReaders replaces the readers for one test, so it does not depend on this machine.
func fakeReaders(t *testing.T, lines map[string]string, files map[string]string) {
	t.Helper()
	oldLine, oldFile := firstLine, readFile
	t.Cleanup(func() { firstLine, readFile = oldLine, oldFile })
	firstLine = func(name string, args ...string) string { return lines[name] }
	readFile = func(path string) ([]byte, error) {
		body, ok := files[path]
		if !ok {
			return nil, os.ErrNotExist
		}
		return []byte(body), nil
	}
}

const pacmanSample = `[2026-10-28T09:03:32+0530] [ALPM] upgraded omarchy (4.0.4-1 -> 4.0.6-1)
[2026-11-02T10:00:00+0530] [ALPM] upgraded omarchy-keyring (1-1 -> 2-1)
[2026-11-19T04:59:37+0530] [ALPM] upgraded omarchy (4.0.6-1 -> 4.5.0-3)
[2026-11-20T08:00:00+0530] [ALPM] upgraded linux (7.2.14-1 -> 7.2.15-1)
`

func TestFactsReadTheVersionsAndHardware(t *testing.T) {
	fakeReaders(t, map[string]string{
		"c3po":            "c3po 0.5.0+4e9be68",
		"nebula":          "0.1.0",
		"tesseract":       "0.1.0-12-g5d42b4d",
		"omarchy-version": "4.5.0-3",
	}, map[string]string{
		pacmanLog:   pacmanSample,
		sysVendor:   "Dell Inc.\n",
		productName: "Precision 3591\n",
		cpuInfo:     "processor\t: 0\nmodel name\t: Intel(R) Core(TM) Ultra 5 135H\n\nprocessor\t: 1\nmodel name\t: Other\n",
		memInfo:     "MemTotal:       65266800 kB\nMemFree:         1000 kB\n",
	})
	got := loadFacts()
	want := facts{
		c3po:      "0.5.0+4e9be68",
		nebula:    "0.1.0",
		tesseract: "0.1.0-12-g5d42b4d",
		omarchy:   "4.5.0-3",
		updated:   "2026-11-19  4.5.0-3",
		hardware:  "Dell Inc. Precision 3591  ·  Intel Core Ultra 5 135H  ·  62 GB",
	}
	if got != want {
		t.Fatalf("%+v", got)
	}
}

func TestMissingFactsAreLeftOut(t *testing.T) {
	fakeReaders(t, map[string]string{
		"tesseract": "tesseract: the tree is not a valid shape",
	}, map[string]string{
		cpuInfo: "model name\t: AMD Ryzen 7\n",
		pacmanLog: "[2026-11-01T01:00:00+0530] [ALPM] installed omarchy (4.0.0-1)\n" +
			"[2026-11-02T01:00:00+0530] [ALPM] installed omarchy-keyring (2-1)\n",
	})
	got := loadFacts()
	if got != (facts{updated: "2026-11-01  4.0.0-1", hardware: "AMD Ryzen 7"}) {
		t.Fatalf("%+v", got)
	}
	fakeReaders(t, map[string]string{"tesseract": strings.Repeat("x", 81)}, nil)
	if got := loadFacts(); got != (facts{}) {
		t.Fatalf("%+v", got)
	}
}

func TestTheMenuShowsTheFacts(t *testing.T) {
	var m tea.Model = model{}
	m, cmd := m.Update(factsMsg{
		c3po:      "0.5.0+4e9be68",
		nebula:    "0.1.0",
		tesseract: "0.1.0-12-g5d42b4d",
		omarchy:   "4.5.0-3",
		updated:   "2026-11-19  4.5.0-3",
		hardware:  "Dell Inc. Precision 3591  ·  Intel Core Ultra 5 135H  ·  62 GB",
	})
	if cmd != nil {
		t.Fatal("facts asked for a command")
	}
	view := m.View()
	for _, want := range []string{
		"r2d2       " + version.String(),
		"c3po       0.5.0+4e9be68",
		"nebula     0.1.0",
		"tesseract  0.1.0-12-g5d42b4d",
		"omarchy    4.5.0-3",
		"updated    2026-11-19  4.5.0-3",
		"hardware   Dell Inc. Precision 3591  ·  Intel Core Ultra 5 135H  ·  62 GB",
		"> web",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q\n%s", want, view)
		}
	}
	if strings.Contains(view, "quit") || strings.Contains(view, "j/k") || strings.Contains(view, "musica") {
		t.Fatalf("shortcuts on the menu\n%s", view)
	}
	plainScreenRows(t, view)
}

func TestTheFirstFrameHasOnlyTheR2d2Version(t *testing.T) {
	view := model{}.View()
	if !strings.Contains(view, "r2d2       "+version.String()) || strings.Contains(view, "c3po ") || strings.Contains(view, "quit") {
		t.Fatalf("%s", view)
	}
}

func TestInitStartsTheDrawAndReadsTheFacts(t *testing.T) {
	fakeReaders(t, map[string]string{"nebula": "0.1.0"}, nil)
	cmd := model{}.Init()
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatalf("%T", cmd())
	}
	var sawFacts bool
	for _, c := range batch {
		if msg, ok := c().(factsMsg); ok {
			sawFacts = msg.nebula == "0.1.0"
		}
	}
	if !sawFacts {
		t.Fatal("Init did not read the facts")
	}
}

func TestCommandFirstLineSkipsAMissingBinary(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if got := commandFirstLine("c3po", "version"); got != "" {
		t.Fatalf("%q", got)
	}
}
