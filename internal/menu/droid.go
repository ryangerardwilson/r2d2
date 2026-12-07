package menu

import (
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
)

// The droid sits above the screen list. It is drawn in black, white, and gray only, with the sequences the web
// comet paints with: the dome and the lit photoreceptor are bright and the body is gray.
const (
	styleActive = "\x1b[1;97m"
	styleMuted  = "\x1b[90m"
	styleReset  = "\x1b[0m"
)

const (
	drawEvery  = 70 * time.Millisecond
	blinkEvery = 420 * time.Millisecond
)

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

const (
	domeLines = 6 // the first lines of droidArt are the dome, through the photoreceptor
	eyeRow    = 5 // the photoreceptor is the O on this line
)

// droidTick reveals the next line while the droid is drawn, and blinks the photoreceptor once it is whole.
type droidTick struct{}

func tickAfter(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return droidTick{} })
}

// ticked reveals one more line, or blinks once the figure is whole, and asks for the next tick.
func (m model) ticked() (tea.Model, tea.Cmd) {
	if m.shown < len(droidArt) {
		m.shown++
		if m.shown < len(droidArt) {
			return m, tickAfter(drawEvery)
		}
		return m, tickAfter(blinkEvery)
	}
	m.dim = !m.dim
	return m, tickAfter(blinkEvery)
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

// droidLines paints the first n lines of the droid, centered in width.
func droidLines(n, width int, dim bool) []string {
	indent := pad(width, artWidth())
	lines := make([]string, 0, n)
	for i, line := range droidArt[:min(n, len(droidArt))] {
		lines = append(lines, indent+paintArt(i, line, dim))
	}
	return lines
}

func paintArt(i int, line string, dim bool) string {
	if i >= domeLines {
		return paint(styleMuted, line)
	}
	if i != eyeRow {
		return paint(styleActive, line)
	}
	at := strings.IndexByte(line, 'O')
	eye := styleActive
	if dim {
		eye = styleMuted
	}
	return paint(styleActive, line[:at]) + paint(eye, "O") + paint(styleActive, line[at+1:])
}

// paint wraps the visible part of s in style and leaves its leading spaces plain.
func paint(style, s string) string {
	body := strings.TrimLeft(s, " ")
	if body == "" {
		return s
	}
	return s[:len(s)-len(body)] + style + body + styleReset
}
