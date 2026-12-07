package menu

import (
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
)

// The droid sits above the screen list. Every line is the same bright white.
const (
	styleActive = "\x1b[1;97m"
	styleMuted  = "\x1b[90m"
	styleReset  = "\x1b[0m"
)

const drawEvery = 70 * time.Millisecond

// droidArt is the R2-D2 picture: a domed head, one photoreceptor, a barrel body, and three feet.
// The letters I, J, L, and O are part of the picture.
var droidArt = []string{
	"             ______             ",
	"          ,-'//__\\\\`-.          ",
	"        ,'  ____      `.        ",
	"       /   / ,-.-.      \\       ",
	"      (/# /__`-'_| || || )      ",
	"      ||# []/()] O || || |      ",
	"    __`------------------'__    ",
	"   |--| |<=={_______}=|| |--|   ",
	"   |  | |-------------|| |  |   ",
	"   |  | |={_______}==>|| |  |   ",
	"   |  | |   |: _ :|   || |  |   ",
	"   > _| |___|:===:|   || |__<   ",
	"   :| | __| |: - :|   || | |:   ",
	"   :| | ==| |: _ :|   || | |:   ",
	"   :| | ==|_|:===:|___||_| |:   ",
	"   :| |___|_|:___:|___||_| |:   ",
	"   :| |||   ||/_\\|| ||| -| |:   ",
	"   ;I_|||[]_||\\_/|| ||| -|_I;   ",
	"   |_ |__________________| _|   ",
	"   | `\\\\\\___|____|____/_//' |   ",
	"   J : |     \\____/     | : L   ",
	"  _|_: |      |__|      | :_|_  ",
	"-/ _-_.'    -/    \\-    `.-_- \\-",
	"/______\\    /______\\    /______\\",
}

// droidTick reveals the next line while the droid is drawn.
type droidTick struct{}

func tickAfter(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return droidTick{} })
}

// ticked reveals one more line. When the figure is whole, the tick stops.
func (m model) ticked() (tea.Model, tea.Cmd) {
	if m.shown >= len(droidArt) {
		return m, nil
	}
	m.shown++
	if m.shown < len(droidArt) {
		return m, tickAfter(drawEvery)
	}
	return m, nil
}

func artWidth() int {
	widest := 0
	for _, line := range droidArt {
		widest = max(widest, utf8.RuneCountInString(line))
	}
	return widest
}

// pad is the indent that centers a block this wide in the terminal. Width 0 is an unknown terminal and gets none.
func pad(width, block int) string {
	if width <= block {
		return ""
	}
	return strings.Repeat(" ", (width-block)/2)
}

// droidLines paints the first n lines of the droid, centered in width, in one bright white.
func droidLines(n, width int) []string {
	indent := pad(width, artWidth())
	lines := make([]string, 0, n)
	for _, line := range droidArt[:min(n, len(droidArt))] {
		lines = append(lines, indent+paint(styleActive, line))
	}
	return lines
}

// paint wraps the visible part of s in style and leaves its leading spaces plain.
func paint(style, s string) string {
	body := strings.TrimLeft(s, " ")
	if body == "" {
		return s
	}
	return s[:len(s)-len(body)] + style + body + styleReset
}
