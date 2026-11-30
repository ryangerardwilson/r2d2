package web

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// The comet is the loading mark: a gray track of middle dots with three bright ones that travel along it and
// wrap. It is drawn only while a read is on the worker, and only in black, white, and gray, with the sequences
// looptab paints with. Writes keep their plain word.
const (
	styleActive = "\x1b[1;97m"
	styleMuted  = "\x1b[90m"
	styleReset  = "\x1b[0m"
)

const (
	tickEvery  = 90 * time.Millisecond
	cometTrack = 10
	cometLen   = 3
)

// tickMsg advances the comet one step.
type tickMsg struct{}

func tick() tea.Cmd {
	return tea.Tick(tickEvery, func(time.Time) tea.Msg { return tickMsg{} })
}

func comet(frame int) string {
	var b strings.Builder
	for i := 0; i < cometTrack; {
		lit, n := cometLit(i, frame), i+1
		for n < cometTrack && cometLit(n, frame) == lit {
			n++
		}
		style := styleMuted
		if lit {
			style = styleActive
		}
		b.WriteString(style + strings.Repeat("·", n-i) + styleReset)
		i = n
	}
	return b.String()
}

func cometLit(i, frame int) bool {
	return ((i-frame)%cometTrack+cometTrack)%cometTrack < cometLen
}

// reading reports whether a read is in the queue.
func (m model) reading() bool {
	for _, j := range m.work {
		if isRead(j.intent) {
			return true
		}
	}
	return false
}

// fetching reports whether load, or the key read every load waits behind, is in the queue.
func (m model) fetching(load intent) bool {
	for _, j := range m.work {
		if _, key := j.intent.(readKey); key || j.intent == load {
			return true
		}
	}
	return false
}

// awaited reports whether this screen's list has not arrived yet and a read for it is queued. A list that has
// arrived, even an empty one, is not awaited during a later read.
func (m model) awaited() bool {
	switch m.screen {
	case scrEssays:
		return m.site.posts == nil && m.fetching(loadEssays{})
	case scrLanding:
		return m.site.landing == nil && m.fetching(loadLanding{})
	case scrPages:
		return m.site.pages == nil && m.fetching(loadPages{})
	case scrKeys:
		return m.site.keys == nil && m.fetching(loadKeys{})
	default:
		return false
	}
}

// vacant is the line a list draws when it has no rows: the comet while the list is awaited, else word.
func (m model) vacant(word string) string {
	if m.awaited() {
		return "  " + comet(m.frame) + "\n"
	}
	return "  " + word + "\n"
}

// runningID is the id of the job on the wire, or 0 when the worker is idle.
func (m model) runningID() int {
	if !m.running || len(m.work) == 0 {
		return 0
	}
	return m.work[0].id
}

// onTick advances the comet and asks for the next tick while a read is queued. An idle screen does not tick.
func (m model) onTick() (tea.Model, tea.Cmd) {
	m.ticking = false
	if !m.reading() {
		return m, nil
	}
	m.frame = (m.frame + 1) % cometTrack
	m.ticking = true
	return m, tick()
}

// withTick starts the one tick chain when a read is queued and no tick is in flight. The tick goes out alone
// when the update had no command, and beside the worker command when the update just put a read on the wire;
// was is the job that was running before the update. Every other command goes back as it is: a write's
// worker, the next job behind a tick already in flight, and a quit.
func (m model) withTick(cmd tea.Cmd, was int) (tea.Model, tea.Cmd) {
	if m.ticking || !m.reading() {
		return m, cmd
	}
	if cmd == nil {
		m.ticking = true
		return m, tick()
	}
	if now := m.runningID(); now != 0 && now != was && isRead(m.work[0].intent) {
		m.ticking = true
		return m, tea.Batch(cmd, tick())
	}
	return m, cmd
}
