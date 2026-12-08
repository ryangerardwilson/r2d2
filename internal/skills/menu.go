package skills

import (
	"strings"

	"github.com/ryangerardwilson/r2d2/internal/quitcode"
)

// menu is r2d2 skills: two rows, Public and Private. Each opens its list.
type menu struct {
	lists  []*model // public, then private
	cursor int
	open   *model // the list shown; nil on the menu
	help   bool
	exit   int
	width  int
	height int
}

func newMenu(public, private *model) *menu {
	return &menu{lists: []*model{public, private}}
}

// loop paints, reads one key, and handles it until the operator quits.
func (u *menu) loop(term screen) error {
	for _, m := range u.lists {
		m.busy = func(text string) {
			m.status, m.alarm = text, false
			m.width, m.height = term.size()
			row, col := m.blockCursor()
			term.paint(m.view(), row, col)
		}
	}
	for {
		u.width, u.height = term.size()
		row, col := 0, 0
		if u.open != nil {
			u.open.width, u.open.height = u.width, u.height
			row, col = u.open.blockCursor()
		}
		term.paint(u.view(), row, col)
		key, err := term.readKey()
		if err != nil {
			return err
		}
		if u.handleKey(key) {
			return nil
		}
	}
}

// handleKey is true when r2d2 skills ends. h in a list comes back here;
// q anywhere quits r2d2.
func (u *menu) handleKey(key string) bool {
	if u.open != nil {
		if !u.open.handleKey(key) {
			return false
		}
		if u.open.exit == quitcode.App {
			u.exit = quitcode.App
			return true
		}
		u.open = nil
		return false
	}
	switch key {
	case "?":
		u.help = !u.help
	case "esc":
		if u.help {
			u.help = false
			return false
		}
		u.exit = 0
		return true
	case "h", "ctrl+c":
		u.exit = 0
		return true
	case "q":
		u.exit = quitcode.App
		return true
	case "j", "down":
		u.cursor = cycled(u.cursor, 1, len(u.lists))
	case "k", "up":
		u.cursor = cycled(u.cursor, -1, len(u.lists))
	case "enter", "l":
		u.help = false
		u.open = u.lists[u.cursor]
		u.open.exit = 0
		u.open.open()
	}
	return false
}

func (u *menu) view() string {
	if u.open != nil {
		return u.open.view()
	}
	if u.help {
		return menuHelpView()
	}
	var b strings.Builder
	b.WriteString(paintStyle(styleTitle, "skills") + "\n\n")
	for i, m := range u.lists {
		prefix, style := "  ", ""
		if i == u.cursor {
			prefix, style = "> ", styleActive
		}
		label := "Public"
		if m.tier == tierPrivate {
			label = "Private"
		}
		b.WriteString(paintStyle(style, prefix+label) + "\n")
	}
	return b.String()
}

func menuHelpView() string {
	lines := []string{
		paintStyle(styleTitle, "skills"),
		"",
		"j/k    move",
		"enter  open",
		"l      open",
		"?      shortcuts",
		"h      back",
		"q      quit",
	}
	return strings.Join(lines, "\n") + "\n"
}
