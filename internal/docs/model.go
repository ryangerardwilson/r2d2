package docs

import (
	"bytes"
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
	styleError  = "\x1b[7m"
	styleReset  = "\x1b[0m"
)

// opTimeout bounds one call to the store.
const opTimeout = time.Minute

// screen is the terminal the listing draws on and reads keys from.
type screen interface {
	size() (width, height int)
	paint(frame string)
	readKey() (string, error)
}

// field is the line the operator types into: a new document, a new
// directory, a rename, or a move.
type field int

const (
	fieldNone field = iota
	fieldCreate
	fieldMkdir
	fieldRename
	fieldMove
)

var fieldLabels = map[field]string{
	fieldCreate: "new document (.md or .xlsx): ",
	fieldMkdir:  "new directory: ",
	fieldRename: "rename to: ",
	fieldMove:   "move into directory (empty is the root): ",
}

// listed is one answer from the listing worker.
type listed struct {
	seq    int
	prefix string
	rows   []entry
	err    error
}

// model is the docs listing. rows is the last listing of prefix and is
// replaced whole.
type model struct {
	store   docStore
	outbox  outbox
	pending map[string]bool
	prefix  string
	rows    []entry
	loading bool
	failed  error
	cursor  int
	// focus is the name the cursor goes to when the next listing arrives.
	focus      string
	status     string
	alarm      bool
	help       bool
	armed      bool // d was pressed: d deletes, any other key names a directory
	field      field
	input      string
	exit       int
	width      int
	height     int
	ready      bool // the bucket is known to exist
	seq        int
	lists      chan listed
	syncs      chan syncResult
	syncing    bool
	syncManual bool
	syncCancel context.CancelFunc
	retryEvery time.Duration
	// editor and workbook build the command that opens a document; run
	// gives it the terminal and waits.
	editor   func(path string) *exec.Cmd
	workbook func(path string) *exec.Cmd
	run      func(*exec.Cmd) error
	// paint shows a frame before a call that may be slow. It is nil in tests.
	paint func()
}

func newModel() *model {
	m := &model{
		store:      store{},
		outbox:     newOutbox(),
		lists:      make(chan listed, 4),
		syncs:      make(chan syncResult, 2),
		retryEvery: retryEvery,
		editor:     editorCommand,
		workbook:   workbookCommand,
		run:        func(cmd *exec.Cmd) error { return cmd.Run() },
	}
	m.refreshPending()
	return m
}


type pressed struct {
	key string
	err error
}

// loop paints the frame, then asks for the listing, then waits for a key or
// the listing. A key is read only after the previous one is handled, so the
// editor's hand-off never races a read for the terminal.
func (m *model) loop(term screen) error {
	defer m.stopSync()
	m.refreshPending()
	m.paint = func() {
		m.width, m.height = term.size()
		term.paint(m.view())
	}
	m.paint()
	m.reload()
	if len(m.pending) > 0 {
		m.startSync(false)
	}
	var tickC <-chan time.Time
	if m.retryEvery > 0 {
		ticker := time.NewTicker(m.retryEvery)
		defer ticker.Stop()
		tickC = ticker.C
	}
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
		case res := <-m.syncs:
			m.synced(res)
		case <-tickC:
			if len(m.pending) > 0 && !m.syncing && m.field == fieldNone {
				m.startSync(false)
			}
		}
	}
}

// reload asks for the listing of prefix off the loop. The bucket is made on
// the first listing when it is missing.
func (m *model) reload() {
	m.seq++
	m.loading = true
	seq, prefix, ready, lists, st := m.seq, m.prefix, m.ready, m.lists, m.store
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()
		l := listed{seq: seq, prefix: prefix}
		if !ready {
			l.err = st.ensure(ctx)
		}
		if l.err == nil {
			l.rows, l.err = st.list(ctx, prefix)
		}
		lists <- l
	}()
}

// listed takes a listing. An answer for an older ask is dropped.
func (m *model) listed(l listed) {
	if l.seq != m.seq {
		return
	}
	m.loading = false
	pendingRows := entries(m.pendingKeys(), m.prefix)
	if l.err != nil {
		m.rows, m.failed = pendingRows, l.err
		m.cursor = m.clamp()
		m.status, m.alarm = l.err.Error(), true
		return
	}
	m.ready = true
	m.rows, m.failed = mergeEntries(l.rows, pendingRows), nil
	m.cursor = m.clamp()
	if m.focus != "" {
		for i, row := range m.rows {
			if row.Name == m.focus {
				m.cursor = i
			}
		}
		m.focus = ""
	}
}

// settle waits for any listing or sync in flight. Tests use it.
func (m *model) settle() {
	for m.loading || m.syncing {
		select {
		case l := <-m.lists:
			m.listed(l)
		case res := <-m.syncs:
			m.synced(res)
		}
	}
}


func (m *model) handleKey(key string) bool {
	if m.field != fieldNone {
		m.fieldKey(key)
		return false
	}
	if m.help {
		switch key {
		case "?", "esc":
			m.help = false
		case "q":
			m.exit = quitcode.App
			return true
		case "ctrl+c":
			m.exit = 0
			return true
		}
		return false
	}
	if m.armed {
		m.armed = false
		m.status = ""
		switch key {
		case "d":
			m.remove()
		case "esc", "ctrl+c":
		default:
			m.ask(fieldMkdir, "")
			if typed(key) {
				m.input = key
			}
		}
		return false
	}
	switch key {
	case "?":
		m.help = true
		m.status = ""
	case "esc", "ctrl+c":
		m.exit = 0
		return true
	case "q":
		m.exit = quitcode.App
		return true
	case "j", "down":
		m.cursor = cycled(m.cursor, 1, len(m.rows))
	case "k", "up":
		m.cursor = cycled(m.cursor, -1, len(m.rows))
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.rows) - 1
	case "l", "right", "enter":
		m.enter()
	case "h", "left":
		m.up()
	case "d":
		m.armed = true
		m.status = "d"
		m.alarm = false
	case "a":
		m.ask(fieldCreate, "")
	case "r":
		m.startRename()
	case "m":
		m.startMove()
	case "s":
		m.startSync(true)
	}

	m.cursor = m.clamp()
	return false
}

// typed reports a key that is text for a field.
func typed(key string) bool {
	if key == "" {
		return false
	}
	for _, r := range key {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	switch key {
	case "up", "down", "left", "right", "home", "end", "enter", "esc", "backspace", "ctrl+c":
		return false
	}
	return true
}

func (m *model) ask(f field, value string) {
	m.field, m.input = f, value
	m.status, m.alarm = "", false
}

func (m *model) startRename() {
	row, ok := m.current()
	if !ok {
		return
	}
	if m.hasPendingFor(row) {
		m.say(pendingBlockMessage(join(m.prefix, row.Name)), true)
		return
	}
	m.ask(fieldRename, row.Name)
}

func (m *model) startMove() {
	row, ok := m.current()
	if !ok {
		return
	}
	if row.Dir {
		m.say("m moves a document, not a directory", true)
		return
	}
	if m.hasPendingFor(row) {
		m.say(pendingBlockMessage(join(m.prefix, row.Name)), true)
		return
	}
	m.ask(fieldMove, "")
}


func (m *model) fieldKey(key string) {
	switch key {
	case "esc", "ctrl+c":
		m.field, m.input = fieldNone, ""
	case "backspace":
		if r := []rune(m.input); len(r) > 0 {
			m.input = string(r[:len(r)-1])
		}
	case "enter":
		f, value := m.field, strings.TrimSpace(m.input)
		m.field, m.input = fieldNone, ""
		m.submit(f, value)
	default:
		if typed(key) {
			m.input += key
		}
	}
}

// submit runs the store call a field asked for and reloads the listing.
func (m *model) submit(f field, value string) {
	row, hasRow := m.current()
	var (
		key  string
		err  error
		verb string
	)
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	switch f {
	case fieldCreate:
		m.busy("creating " + value)
		key, err = m.store.create(ctx, m.prefix, value)
		verb = "created "
	case fieldMkdir:
		m.busy("creating " + value)
		key, err = m.store.mkdir(ctx, m.prefix, value)
		verb = "created "
	case fieldRename:
		if !hasRow {
			return
		}
		if m.hasPendingFor(row) {
			m.say(pendingBlockMessage(join(m.prefix, row.Name)), true)
			return
		}
		m.busy("renaming " + row.Name)
		key, err = m.store.rename(ctx, m.prefix, row, value)
		verb = "renamed to "
	case fieldMove:
		if !hasRow {
			return
		}
		if m.hasPendingFor(row) {
			m.say(pendingBlockMessage(join(m.prefix, row.Name)), true)
			return
		}
		m.busy("moving " + row.Name)
		key, err = m.store.move(ctx, m.prefix, row, value)
		verb = "moved to "
	}
	if err != nil {
		m.say(err.Error(), true)
		return
	}
	if parent(key) == m.prefix {
		m.focus = base(key)
	}
	m.reload()
	m.say(verb+shown(key), false)
}

// remove deletes the current document, or the current directory when it is
// empty.
func (m *model) remove() {
	row, ok := m.current()
	if !ok {
		return
	}
	if m.hasPendingFor(row) {
		m.say(pendingBlockMessage(join(m.prefix, row.Name)), true)
		return
	}
	m.busy("deleting " + row.Name)

	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := m.store.remove(ctx, m.prefix, row); err != nil {
		m.say(err.Error(), true)
		return
	}
	m.reload()
	m.say("deleted "+shown(join(m.prefix, row.Name)), false)
}

// enter goes into the current directory, or opens the current document.
func (m *model) enter() {
	row, ok := m.current()
	if !ok {
		return
	}
	if row.Dir {
		m.prefix = join(m.prefix, row.Name)
		m.rows, m.cursor, m.status = nil, 0, ""
		m.reload()
		return
	}
	m.open(row)
}

// up goes to the parent prefix. At the root it stays.
func (m *model) up() {
	if m.prefix == "" {
		return
	}
	m.focus = base(m.prefix)
	m.prefix = parent(m.prefix)
	m.rows, m.cursor, m.status = nil, 0, ""
	m.reload()
}

// open copies the document (from local unsaved edits if present, otherwise
// from nebula) into a temp file, runs the editor or xl on it, and puts the
// file back when it exits 0 with changes. On a failed put the edited copy is
// persisted in the local outbox so edits are never lost.
func (m *model) open(row entry) {
	m.stopSync()
	key := join(m.prefix, row.Name)
	dir, err := os.MkdirTemp("", "r2d2-docs-*")
	if err != nil {
		m.say(err.Error(), true)
		return
	}
	keepTemp := false
	defer func() {
		if !keepTemp {
			_ = os.RemoveAll(dir)
		}
	}()
	local := filepath.Join(dir, row.Name)
	hasPending, ok := m.prepareLocal(key, local)
	if !ok {
		return
	}
	before, beforeErr := os.ReadFile(local)
	command := m.editor
	if isWorkbook(row.Name) {
		command = m.workbook
	}
	cmd := command(local)
	if err := m.run(cmd); err != nil {
		m.say(fmt.Sprintf("%s failed (%s); %s is unchanged", filepath.Base(cmd.Path), err, key), true)
		return
	}
	after, afterErr := os.ReadFile(local)
	if !hasPending && beforeErr == nil && afterErr == nil && bytes.Equal(before, after) {
		m.say("no change to "+shown(key), false)
		return
	}
	m.busy("saving " + key)
	put, cancelPut := context.WithTimeout(context.Background(), opTimeout)
	defer cancelPut()
	if err := m.store.put(put, local, key); err != nil {
		keepTemp = m.persistFailedSave(key, local, err)
		return
	}
	if hasPending {
		_ = m.outbox.remove(key)
		m.refreshPending()
	}
	m.focus = row.Name
	m.reload()
	m.say("saved "+shown(key), false)
}

func (m *model) prepareLocal(key, local string) (hasPending bool, ok bool) {
	if _, pending := m.outbox.path(key); pending {
		if err := m.outbox.copyTo(key, local); err != nil {
			m.say(fmt.Sprintf("could not read local unsaved %s: %s", key, err), true)
			return true, false
		}
		return true, true
	}
	m.busy("getting " + key)
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := m.store.get(ctx, key, local); err != nil {
		m.say(fmt.Sprintf("could not get %s: %s", key, err), true)
		return false, false
	}
	return false, true
}

func (m *model) persistFailedSave(key, local string, putErr error) (keepTemp bool) {
	if _, saveErr := m.outbox.save(key, local); saveErr != nil {
		m.say(fmt.Sprintf("could not save %s (%s) or keep locally (%s); file left at %s", key, putErr, saveErr, local), true)
		return true
	}
	m.refreshPending()
	if isOffline(putErr) {
		m.say(fmt.Sprintf("offline: %s kept locally; will sync when online (s to retry)", shown(key)), true)
		return false
	}
	m.say(fmt.Sprintf("could not save %s (%s); kept locally (s to retry)", shown(key), putErr), true)
	return false
}

func (m *model) current() (entry, bool) {

	if len(m.rows) == 0 {
		return entry{}, false
	}
	return m.rows[m.clamp()], true
}

func (m *model) say(text string, alarm bool) {
	m.status, m.alarm = text, alarm
}

// busy names a store call on the screen before it runs.
func (m *model) busy(text string) {
	m.say(text, false)
	if m.paint != nil {
		m.paint()
	}
}

func (m *model) clamp() int {
	if len(m.rows) == 0 || m.cursor < 0 {
		return 0
	}
	if m.cursor >= len(m.rows) {
		return len(m.rows) - 1
	}
	return m.cursor
}

func cycled(cursor, delta, n int) int {
	if n <= 0 {
		return 0
	}
	if cursor < 0 {
		cursor = 0
	} else if cursor >= n {
		cursor = n - 1
	}
	return (cursor + delta%n + n) % n
}

func (m *model) view() string {
	if m.help {
		return helpView()
	}
	var b strings.Builder
	title := paintStyle(styleTitle, "docs") + "  " + paintStyle(styleMuted, shown(m.prefix))
	if n := len(m.pending); n > 0 {
		title += "  " + paintStyle(styleError, fmt.Sprintf("%d unsaved", n))
	}
	if m.syncing {
		title += "  " + paintStyle(styleMuted, "syncing")
	}
	if m.loading {
		title += "  " + paintStyle(styleMuted, "loading")
	}

	fmt.Fprintf(&b, "%s\n\n", title)
	if len(m.rows) == 0 {
		if m.failed == nil && !m.loading {
			b.WriteString("no documents\n")
		}
	} else {
		start, end := m.window()
		for i := start; i < end; i++ {
			prefix, style := "  ", ""
			if i == m.clamp() {
				prefix, style = "> ", styleActive
			}
			name := m.rows[i].Name
			if m.rows[i].Dir {
				name += "/"
			}
			if m.hasPendingFor(m.rows[i]) {
				name += "  [unsaved]"
			}
			b.WriteString(paintStyle(style, truncate(prefix+name, m.width)))

			b.WriteByte('\n')
		}
	}
	if m.field != fieldNone {
		fmt.Fprintf(&b, "\n%s%s_\n", fieldLabels[m.field], m.input)
	} else if m.status != "" {
		style := styleMuted
		if m.alarm {
			style = styleError
		}
		fmt.Fprintf(&b, "\n%s\n", paintStyle(style, m.status))
	}
	return b.String()
}

func helpView() string {
	lines := []string{
		paintStyle(styleTitle, "docs"),
		"",
		"j/k    move",
		"l      open the directory or the document",
		"h      parent directory",
		"a      new document (.md or .xlsx)",
		"d      new directory",
		"dd     delete the document or an empty directory",
		"r      rename",
		"m      move the document into a directory",
		"s      sync unsaved documents",
		"?      shortcuts",

		"q      quit",
	}
	return strings.Join(lines, "\n") + "\n"
}

func (m *model) window() (int, int) {
	rows := m.height - 5
	if m.height <= 0 || rows < 1 || len(m.rows) <= rows {
		return 0, len(m.rows)
	}
	start := 0
	if m.cursor >= rows {
		start = m.cursor - rows + 1
	}
	end := start + rows
	if end > len(m.rows) {
		end = len(m.rows)
	}
	return start, end
}

func paintStyle(style, text string) string {
	if style == "" {
		return text
	}
	return style + text + styleReset
}

func truncate(value string, width int) string {
	if width <= 4 || len(value) <= width {
		return value
	}
	return value[:width-3] + "..."
}
