package l337screen

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/l337/memory"
	"github.com/ryangerardwilson/r2d2/internal/quitcode"
)

type actionDoneMsg struct {
	status string
	err    error
}

type editDoneMsg struct {
	key     string
	tmpPath string
	isNew   bool
	err     error
}

type model struct {
	eng           *memory.Engine
	entries       []memory.Entry
	cursor        int
	preview       string
	status        string
	confirmDelete bool
	showHelp      bool
	width         int
	height        int
	exitCode      int
}

func newModel(eng *memory.Engine) model {
	m := model{eng: eng}
	m.reload()
	return m
}

func (m *model) reload() {
	files, err := m.eng.ListFiles("")
	if err != nil {
		m.status = "load error: " + err.Error()
		return
	}
	m.entries = files
	if m.cursor >= len(m.entries) && len(m.entries) > 0 {
		m.cursor = len(m.entries) - 1
	}
	if len(m.entries) == 0 {
		m.cursor = 0
		m.preview = ""
		return
	}
	m.loadPreview()
}

func (m *model) loadPreview() {
	if len(m.entries) == 0 {
		m.preview = ""
		return
	}
	body, err := m.eng.ReadFile(m.entries[m.cursor].Key)
	if err != nil {
		m.preview = "(unable to read: " + err.Error() + ")"
		return
	}
	m.preview = body
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case actionDoneMsg:
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
		} else {
			m.status = msg.status
		}
		m.reload()
		return m, nil
	case editDoneMsg:
		return m.finishEdit(msg)
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m model) finishEdit(msg editDoneMsg) (tea.Model, tea.Cmd) {
	defer os.Remove(msg.tmpPath)
	if msg.err != nil {
		m.status = "edit cancelled: " + msg.err.Error()
		return m, nil
	}
	data, err := os.ReadFile(msg.tmpPath)
	if err != nil {
		m.status = "read edit error: " + err.Error()
		return m, nil
	}
	ctx := context.Background()
	if msg.isNew {
		text := strings.TrimSpace(string(data))
		if text == "" {
			m.status = "empty note skipped"
			return m, nil
		}
		key, err := m.eng.Remember(ctx, memory.GlobalScope, "operator", text)
		if err != nil {
			m.status = "save error: " + err.Error()
			return m, nil
		}
		m.status = "remembered " + key
	} else {
		if err := m.eng.WriteFile(ctx, msg.key, string(data)); err != nil {
			m.status = "save error: " + err.Error()
			return m, nil
		}
		m.status = "saved " + msg.key
	}
	m.reload()
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.confirmDelete {
		m.confirmDelete = false
		if key == "y" && len(m.entries) > 0 {
			target := m.entries[m.cursor].Key
			return m, func() tea.Msg {
				err := m.eng.DeleteFile(context.Background(), target)
				return actionDoneMsg{status: "deleted " + target, err: err}
			}
		}
		m.status = "delete cancelled"
		return m, nil
	}
	switch key {
	case "q", "ctrl+c":
		m.exitCode = quitcode.App
		return m, tea.Quit
	case "esc", "h":
		m.exitCode = 0
		return m, tea.Quit
	case "?":
		m.showHelp = !m.showHelp
		return m, nil
	case "j", "down":
		if len(m.entries) > 0 {
			m.cursor = (m.cursor + 1) % len(m.entries)
			m.loadPreview()
		}
		return m, nil
	case "k", "up":
		if len(m.entries) > 0 {
			m.cursor = (m.cursor - 1 + len(m.entries)) % len(m.entries)
			m.loadPreview()
		}
		return m, nil
	case "enter", "l":
		return m.openSelected()
	case "n":
		return m.openNewNote()
	case "d":
		if len(m.entries) > 0 {
			m.confirmDelete = true
			m.status = "delete " + m.entries[m.cursor].Key + "? (y/N)"
		}
		return m, nil
	case "s":
		m.status = "syncing with nebula s3..."
		return m, func() tea.Msg {
			pulled, pushed, err := m.eng.Sync(context.Background())
			return actionDoneMsg{status: fmt.Sprintf("sync: pulled=%d pushed=%d", pulled, pushed), err: err}
		}
	case "H":
		m.status = "harvesting agent transcripts..."
		return m, func() tea.Msg {
			rep, err := m.eng.Harvest(context.Background())
			return actionDoneMsg{status: fmt.Sprintf("harvest: scanned=%d obs=%d", rep.SessionsScanned, rep.Observations), err: err}
		}
	case "D":
		scope := memory.GlobalScope
		if len(m.entries) > 0 && m.entries[m.cursor].Scope != "" {
			scope = m.entries[m.cursor].Scope
		}
		m.status = "dreaming " + scope + "..."
		return m, func() tea.Msg {
			rep, err := m.eng.Dream(context.Background(), true, scope)
			return actionDoneMsg{status: fmt.Sprintf("dream: topics=%d archived=%d", rep.TopicsWritten, rep.InboxArchived), err: err}
		}
	}
	return m, nil
}

func (m model) openSelected() (tea.Model, tea.Cmd) {
	if len(m.entries) == 0 {
		return m, nil
	}
	key := m.entries[m.cursor].Key
	body, err := m.eng.ReadFile(key)
	if err != nil {
		m.status = "read error: " + err.Error()
		return m, nil
	}
	return m.launchEditor(key, body, false)
}

func (m model) openNewNote() (tea.Model, tea.Cmd) {
	return m.launchEditor("", "", true)
}

func (m model) launchEditor(key, initial string, isNew bool) (tea.Model, tea.Cmd) {
	ed := editorBinary()
	if _, err := exec.LookPath(ed); err != nil {
		m.status = ed + " is not on PATH"
		return m, nil
	}
	tmp, err := os.CreateTemp("", "r2d2-l337-*.md")
	if err != nil {
		m.status = err.Error()
		return m, nil
	}
	tmpPath := tmp.Name()
	_, _ = tmp.WriteString(initial)
	_ = tmp.Close()
	cmd := exec.Command(ed, tmpPath)
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return editDoneMsg{key: key, tmpPath: tmpPath, isNew: isNew, err: err}
	})
}

func editorBinary() string {
	if v := os.Getenv("VISUAL"); v != "" {
		return v
	}
	if v := os.Getenv("EDITOR"); v != "" {
		return v
	}
	return "vim"
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("l337 shared memory (%d files)\n\n", len(m.entries)))
	if len(m.entries) == 0 {
		b.WriteString("  (no memory entries yet; press n to remember or s to sync)\n")
	} else {
		listLimit := 14
		if m.height > 20 {
			listLimit = m.height/2 - 3
		}
		start := 0
		if m.cursor >= listLimit {
			start = m.cursor - listLimit + 1
		}
		end := start + listLimit
		if end > len(m.entries) {
			end = len(m.entries)
		}
		for i := start; i < end; i++ {
			e := m.entries[i]
			mark := "  "
			if i == m.cursor {
				mark = "> "
			}
			b.WriteString(fmt.Sprintf("%s[%-5s] %s\n", mark, e.Kind, e.Key))
		}
		b.WriteString("\n--- preview ---\n")
		lines := strings.Split(m.preview, "\n")
		maxPreview := 12
		if m.height > 24 {
			maxPreview = m.height - listLimit - 8
		}
		if maxPreview < 4 {
			maxPreview = 4
		}
		for i := 0; i < len(lines) && i < maxPreview; i++ {
			b.WriteString(lines[i] + "\n")
		}
	}
	if m.status != "" {
		b.WriteString("\n" + m.status + "\n")
	}
	if m.showHelp {
		b.WriteString("\nj/k move  enter/l edit  n new  d delete  s sync  H harvest  D dream  h back  q quit\n")
	}
	return b.String()
}
