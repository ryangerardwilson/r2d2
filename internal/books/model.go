package books

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ryangerardwilson/r2d2/internal/quitcode"
)

const (
	styleTitle  = "\x1b[1m"
	styleActive = "\x1b[1;97m"
	styleMuted  = "\x1b[90m"
	styleReset  = "\x1b[0m"
	opTimeout   = time.Minute
)

type screen interface {
	size() (width, height int)
	paint(frame string)
	readKey() (string, error)
}

type model struct {
	store   store
	prefix  string
	rows    []entry
	loading bool
	failed  error
	cursor  int
	status  string
	alarm   bool
	help    bool
	exit    int
	width   int
	height  int
	ready   bool
	seq     int
	lists   chan listed
	viewer  func(path string) *exec.Cmd
	run     func(*exec.Cmd) error
	paint   func()
}

type listed struct {
	seq    int
	rows   []entry
	err    error
	prefix string
}

func newModel() *model {
	return &model{
		lists:  make(chan listed, 4),
		viewer: viewerCommand,
		run:    func(cmd *exec.Cmd) error { return cmd.Run() },
	}
}

type pressed struct {
	key string
	err error
}

func (m *model) loop(term screen) error {
	m.paint = func() {
		m.width, m.height = term.size()
		term.paint(m.view())
	}
	m.paint()
	m.reload()
	keys := make(chan pressed, 1)
	reading := false
	for {
		m.paint()
		if !reading {
			reading = true
			go func() {
				key, err := term.readKey()
				keys <- pressed{key, err}
			}()
		}
		select {
		case p := <-keys:
			reading = false
			if p.err != nil {
				return p.err
			}
			if m.handleKey(p.key) {
				return nil
			}
		case l := <-m.lists:
			m.listed(l)
		}
	}
}

func (m *model) reload() {
	m.loading = true
	m.seq++
	seq := m.seq
	prefix := m.prefix
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()
		if !m.ready {
			if err := m.store.ensure(ctx); err != nil {
				m.lists <- listed{seq: seq, err: err, prefix: prefix}
				return
			}
		}
		rows, err := m.store.list(ctx, prefix)
		m.lists <- listed{seq: seq, rows: rows, err: err, prefix: prefix}
	}()
}

func (m *model) listed(l listed) {
	if l.seq != m.seq || l.prefix != m.prefix {
		return
	}
	m.loading = false
	if l.err != nil {
		m.failed = l.err
		m.say(l.err.Error(), true)
		return
	}
	m.ready = true
	m.failed = nil
	m.rows = l.rows
	if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *model) handleKey(key string) bool {
	if m.help {
		if key == "?" || key == "q" || key == "esc" || key == "ctrl+c" {
			if key == "?" {
				m.help = false
				return false
			}
			m.exit = quitcode.App
			return true
		}
		return false
	}
	switch key {
	case "q", "ctrl+c":
		m.exit = quitcode.App
		return true
	case "esc":
		m.exit = 0
		return true
	case "?":
		m.help = true
	case "j", "down":
		m.move(1)
	case "k", "up":
		m.move(-1)
	case "h", "left":
		if m.prefix != "" {
			m.prefix = parent(m.prefix)
			m.cursor = 0
			m.reload()
		}
	case "l", "right", "enter":
		m.open()
	}
	return false
}

func (m *model) move(delta int) {
	if len(m.rows) == 0 {
		return
	}
	m.cursor = (m.cursor + delta + len(m.rows)) % len(m.rows)
}

func (m *model) open() {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return
	}
	row := m.rows[m.cursor]
	if row.Dir {
		m.prefix = join(m.prefix, row.Name)
		m.cursor = 0
		m.reload()
		return
	}
	key := join(m.prefix, row.Name)
	dir, err := os.MkdirTemp("", "r2d2-books-*")
	if err != nil {
		m.say(err.Error(), true)
		return
	}
	defer os.RemoveAll(dir)
	local := filepath.Join(dir, row.Name)
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := m.store.get(ctx, key, local); err != nil {
		m.say(fmt.Sprintf("could not get %s: %s", key, err), true)
		return
	}
	if err := m.run(m.viewer(local)); err != nil {
		m.say(fmt.Sprintf("zathura failed (%s)", err), true)
	}
}

func (m *model) say(text string, alarm bool) {
	m.status = text
	m.alarm = alarm
}

func (m *model) view() string {
	var b strings.Builder
	title := "books"
	if m.prefix != "" {
		title += "  " + m.prefix
	}
	b.WriteString(styleTitle + title + styleReset + "\n")
	if m.help {
		b.WriteString(Help)
		return b.String()
	}
	switch {
	case m.failed != nil && len(m.rows) == 0:
		b.WriteString(m.failed.Error() + "\n")
	case m.loading && len(m.rows) == 0:
		b.WriteString(styleMuted + "loading" + styleReset + "\n")
	case len(m.rows) == 0:
		b.WriteString("no books\n")
	default:
		for i, row := range m.rows {
			mark := "  "
			name := row.Name
			if row.Dir {
				name += "/"
			}
			if i == m.cursor {
				mark = "> "
				b.WriteString(styleActive + mark + name + styleReset + "\n")
			} else {
				b.WriteString(mark + name + "\n")
			}
		}
	}
	if m.status != "" {
		b.WriteString(m.status + "\n")
	}
	return b.String()
}
