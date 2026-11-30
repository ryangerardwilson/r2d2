package menu

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/r2d2/internal/quitcode"
)

func TestMenuMarksTheFirstScreen(t *testing.T) {
	text := model{}.View()
	if !strings.Contains(text, "> web") || !strings.Contains(text, "cyclotree") || !strings.Contains(text, "looptab") || !strings.Contains(text, "slack") {
		t.Fatalf("%s", text)
	}
	if strings.Contains(text, "> cyclotree") {
		t.Fatalf("cursor started on the second row\n%s", text)
	}
}

func TestMenuMovesAndWraps(t *testing.T) {
	var m tea.Model = model{}
	m, _ = m.Update(key("j"))
	text := m.View()
	if !strings.Contains(text, "> cyclotree") {
		t.Fatalf("%s", text)
	}
	m, _ = m.Update(key("k"))
	if !strings.Contains(m.View(), "> web") {
		t.Fatalf("%s", m.View())
	}
	m, _ = m.Update(key("k"))
	if !strings.Contains(m.View(), "> skills") {
		t.Fatalf("wrap\n%s", m.View())
	}
	m, _ = m.Update(key("j"))
	if !strings.Contains(m.View(), "> web") || strings.Contains(m.View(), "> skills") {
		t.Fatalf("back\n%s", m.View())
	}
}

func TestMenuListsHealthButNotMusica(t *testing.T) {
	text := model{}.View()
	if !strings.Contains(text, "health       background jobs and nebula backups") {
		t.Fatalf("missing health\n%s", text)
	}
	if strings.Contains(text, "musica") {
		t.Fatalf("the menu lists musica\n%s", text)
	}
}

func TestMenuListsRec(t *testing.T) {
	text := model{}.View()
	if !strings.Contains(text, "rec          screen recorder and camera") {
		t.Fatalf("%s", text)
	}
}

func TestMenuHidesShortcutsUntilQuestionMark(t *testing.T) {
	text := model{}.View()
	if strings.Contains(text, "j/k") || strings.Contains(text, "quit") {
		t.Fatalf("shortcuts on the menu:\n%s", text)
	}
	var m tea.Model = model{}
	m, _ = m.Update(key("?"))
	shown := m.View()
	if !strings.Contains(shown, "j/k    move") || !strings.Contains(shown, "l      open") || !strings.Contains(shown, "q      quit") || strings.Contains(shown, "> web") {
		t.Fatalf("help:\n%s", shown)
	}
	m, _ = m.Update(key("j"))
	m, _ = m.Update(key("?"))
	if !strings.Contains(m.View(), "> web") || strings.Contains(m.View(), "j/k") {
		t.Fatalf("after toggle:\n%s", m.View())
	}
}

func TestExitStatusKeepsACleanReturn(t *testing.T) {
	if exitStatus(nil) != "" {
		t.Fatal(exitStatus(nil))
	}
}

func key(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestMenuListsSkills(t *testing.T) {
	if text := (model{}).View(); !strings.Contains(text, "skills       shared skills for Claude Code, Grok Build, and Codex") {
		t.Fatalf("missing skills\n%s", text)
	}
}

func TestHStaysOnTheMenuAndLOpens(t *testing.T) {
	next, cmd := model{}.Update(key("h"))
	if cmd != nil || !strings.Contains(next.View(), "> web") {
		t.Fatalf("h left the menu\n%s", next.View())
	}
	_, cmd = model{}.Update(key("l"))
	if cmd == nil {
		t.Fatal("l did not open")
	}
}

func TestAScreenQuitClosesTheMenu(t *testing.T) {
	app := exec.Command("sh", "-c", fmt.Sprintf("exit %d", quitcode.App))
	_, cmd := model{}.Update(cameBack{app.Run()})
	if cmd == nil {
		t.Fatal("q from a screen left the menu up")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q from a screen left the menu up")
	}
	failed := exec.Command("sh", "-c", "exit 1")
	next, cmd := model{}.Update(cameBack{failed.Run()})
	if cmd != nil || !strings.Contains(next.(model).status, "screen exited 1") {
		t.Fatalf("cmd %v status %q", cmd, next.(model).status)
	}
}
