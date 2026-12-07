package menu

import (
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/r2d2/internal/screen"
)

var (
	colorSGR = regexp.MustCompile(`\x1b\[(3[1-6]|9[1-6])`)
	anySGR   = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

func tickOnce(t *testing.T, m tea.Model) (tea.Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(droidTick{})
	if cmd == nil {
		t.Fatal("a tick did not ask for the next tick")
	}
	return next, cmd
}

// plainScreenRows fails unless every screen row is exactly two spaces or "> " plus its line.
func plainScreenRows(t *testing.T, view string) {
	t.Helper()
	lines := strings.Split(view, "\n")
	for _, s := range screen.Screens {
		found := false
		for _, line := range lines {
			if line == "  "+s.Line() || line == "> "+s.Line() {
				found = true
			}
		}
		if !found {
			t.Fatalf("no plain row for %s\n%q", s.Name, view)
		}
	}
}

// artLine is line i of the droid as it is painted with no width and a lit photoreceptor.
func artLine(i int) string { return droidLines(i+1, 0, false)[i] }

func TestTheDroidDrawsFromTheDome(t *testing.T) {
	art := strings.Join(droidArt, "\n")
	only := regexp.MustCompile(`[^A-Za-z]`).ReplaceAllString(art, "")
	if len(droidArt) != 24 || artWidth() != 32 || strings.Trim(only, "IJLO") != "" {
		t.Fatalf("%d lines, %d wide, letters %s", len(droidArt), artWidth(), only)
	}
	for _, r := range "IJLO" {
		if !strings.ContainsRune(only, r) {
			t.Fatalf("missing %c", r)
		}
	}
	if strings.Contains(art, "quit") || strings.Contains(art, "j/k") || strings.Contains(art, "musica") {
		t.Fatal("the picture contains a forbidden word")
	}
	dome := artLine(0)
	var m tea.Model = model{}
	m, _ = tickOnce(t, m)
	first := m.View()
	m, _ = tickOnce(t, m)
	second := m.View()
	if first == second {
		t.Fatalf("two ticks drew the same frame\n%s", first)
	}
	for _, view := range []string{first, second} {
		if !strings.HasPrefix(view, dome+"\n") {
			t.Fatalf("no dome\n%s", view)
		}
		if colorSGR.MatchString(view) {
			t.Fatalf("colored\n%q", view)
		}
		plainScreenRows(t, view)
	}
}

func TestTheFinishedDroidBlinksOnlyItsEye(t *testing.T) {
	var m tea.Model = model{}
	var cmd tea.Cmd
	for range droidArt {
		m, cmd = tickOnce(t, m)
	}
	if m.(model).shown != len(droidArt) || cmd == nil {
		t.Fatalf("shown %d of %d", m.(model).shown, len(droidArt))
	}
	before := m.View()
	m, _ = tickOnce(t, m)
	after := m.View()
	if before == after {
		t.Fatal("the photoreceptor did not blink")
	}
	if anySGR.ReplaceAllString(before, "") != anySGR.ReplaceAllString(after, "") {
		t.Fatalf("the outline changed\n%s\n%s", before, after)
	}
	lit := styleActive + "O" + styleReset
	dim := styleMuted + "O" + styleReset
	if !strings.Contains(before, lit) || !strings.Contains(after, dim) {
		t.Fatalf("eye\n%q\n%q", before, after)
	}
	if strings.Replace(before, lit, dim, 1) != after {
		t.Fatalf("more than the photoreceptor changed\n%q\n%q", before, after)
	}
}

func TestKeysStayLiveWhileTheDroidDraws(t *testing.T) {
	var m tea.Model = model{}
	m, _ = tickOnce(t, m) // the next tick is now in flight
	m, cmd := m.Update(key("j"))
	if cmd != nil || !strings.Contains(m.View(), "> cyclotree") {
		t.Fatalf("j during the draw: cmd %v\n%s", cmd, m.View())
	}
	m, cmd = m.Update(key("h"))
	if cmd != nil || !strings.Contains(m.View(), "> cyclotree") {
		t.Fatalf("h during the draw: cmd %v\n%s", cmd, m.View())
	}
	m, _ = tickOnce(t, m)
	if m.(model).shown != 2 || m.(model).cursor != 1 {
		t.Fatalf("shown %d cursor %d", m.(model).shown, m.(model).cursor)
	}
}

func TestHelpHidesTheDroid(t *testing.T) {
	var m tea.Model = model{shown: len(droidArt)}
	m, _ = m.Update(key("?"))
	if strings.Contains(m.View(), artLine(0)) || strings.Contains(m.View(), "> web") {
		t.Fatalf("help\n%s", m.View())
	}
	m, _ = m.Update(key("?"))
	if !strings.HasPrefix(m.View(), artLine(0)) {
		t.Fatalf("after help\n%s", m.View())
	}
}

func TestTheDroidIsCentered(t *testing.T) {
	var m tea.Model = model{shown: len(droidArt)}
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 60})
	indent := strings.Repeat(" ", (80-artWidth())/2)
	for i, line := range droidLines(len(droidArt), 80, false) {
		if !strings.HasPrefix(line, indent+droidArt[i][:len(droidArt[i])-len(strings.TrimLeft(droidArt[i], " "))]) {
			t.Fatalf("line %d %q", i, line)
		}
	}
	if !strings.HasPrefix(m.View(), indent+artLine(0)+"\n"+indent+artLine(1)+"\n") {
		t.Fatalf("dome not centered\n%q", m.View())
	}
	plainScreenRows(t, m.View())
}

func TestAShortTerminalDropsTheDroidFromTheBottom(t *testing.T) {
	m := model{shown: len(droidArt), height: 40}
	full := strings.Count(m.View(), "\n") + 1
	if full > 40 {
		t.Fatalf("%d lines in 40", full)
	}
	m.height = full - 3
	short := m.View()
	if lines := strings.Count(short, "\n") + 1; lines > m.height {
		t.Fatalf("%d lines in %d", lines, m.height)
	}
	if !strings.HasPrefix(short, artLine(0)) || strings.Contains(short, artLine(len(droidArt)-1)) {
		t.Fatalf("short\n%s", short)
	}
	m.height = 3
	tiny := m.View()
	if strings.Contains(tiny, artLine(0)) || !strings.Contains(tiny, "> web") {
		t.Fatalf("tiny\n%s", tiny)
	}
	plainScreenRows(t, tiny)
}
