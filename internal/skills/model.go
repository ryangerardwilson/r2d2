package skills

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ryangerardwilson/r2d2/internal/quitcode"
)

const (
	styleTitle  = "\x1b[1m"
	styleActive = "\x1b[1;97m"
	styleMuted  = "\x1b[90m"
	styleError  = "\x1b[7m"
	styleReset  = "\x1b[0m"
	maxName     = 64
)

var (
	errNoVim   = errors.New("vim is not on PATH")
	namePat    = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)
	errBadName = errors.New("a name is lowercase letters, digits, and hyphens, and does not start or end with a hyphen")
)

// screen is the terminal the list draws on and reads keys from.
// paint draws frame. A positive cursor row places a steady block cursor
// at that 1-based cell. A zero row hides the cursor.
type screen interface {
	size() (width, height int)
	paint(frame string, cursorRow, cursorCol int)
	readKey() (string, error)
}

// model is the skill list over the working copy.
type model struct {
	repo       *repo
	rows       []string
	cursor     int
	help       bool
	exit       int
	note       string // the clone's state
	broken     error  // set when the directory is not the skills repository
	writable   bool
	status     string
	alarm      bool    // status is an error
	naming     *string // the name typed after n, rn, or p; nil when not asking
	renameFrom string  // the skill rn is renaming; empty when creating
	promoting  bool    // the name typed is a private skill to promote
	newTier    tier    // the tier n gives the new skill; tab switches it
	removing   string  // the skill d asked about; empty when not asking
	leader     string  // r while waiting for the second key of rn or rr
	promote    string  // the private skill whose promotion diff is shown
	diff       []string
	diffTop    int // the first diff line shown
	width      int
	height     int
	lookVim    func() (string, error)
	openVim    func(vim, path string) error
	// busy paints a frame that names the step running, before it blocks.
	busy func(text string)
	// c3po makes every skill write. stageRoot holds the drafts vim edits,
	// outside the checkout; empty is the system temporary directory.
	c3po      c3poFunc
	stageRoot string
	// hosts install the skills plugin from main; run runs their commands.
	hosts []host
	run   runFunc
}

// loop paints, reads one key, and handles it until the operator quits.
func (m *model) loop(term screen) error {
	m.busy = func(text string) {
		m.status, m.alarm = text, false
		m.width, m.height = term.size()
		row, col := m.blockCursor()
		term.paint(m.view(), row, col)
	}
	m.busy("syncing")
	m.apply(m.repo.open(context.Background()))
	m.status = ""
	for {
		m.width, m.height = term.size()
		row, col := m.blockCursor()
		term.paint(m.view(), row, col)
		key, err := term.readKey()
		if err != nil {
			return err
		}
		if m.handleKey(key) {
			return nil
		}
	}
}

// apply takes the clone's state and lists the skills.
func (m *model) apply(st state) {
	m.note, m.writable, m.broken = st.note, st.writable, st.broken
	if m.broken != nil {
		m.rows, m.cursor = nil, 0
		return
	}
	m.reload("")
}

// reload lists the skills again and keeps the cursor on name when it is
// listed, or on the row it was on.
func (m *model) reload(name string) {
	rows, err := m.repo.skills()
	if err != nil {
		m.status, m.alarm = err.Error(), true
	}
	m.rows = rows
	for i, row := range rows {
		if row == name {
			m.cursor = i
		}
	}
	m.cursor = m.clamp()
}

func (m *model) handleKey(key string) bool {
	switch {
	case m.naming != nil:
		m.typeName(key)
	case m.removing != "":
		m.answer(key)
	case m.promote != "":
		m.diffKey(key)
	case m.leader != "":
		m.leaderKey(key)
	case m.help:
		return m.helpKey(key)
	default:
		return m.listKey(key)
	}
	return false
}

func (m *model) helpKey(key string) bool {
	switch key {
	case "?", "esc":
		m.help = false
	case "h", "ctrl+c":
		m.exit = 0
		return true
	case "q":
		m.exit = quitcode.App
		return true
	}
	return false
}

func (m *model) listKey(key string) bool {
	switch key {
	case "h", "esc", "ctrl+c":
		m.exit = 0
		return true
	case "q":
		m.exit = quitcode.App
		return true
	case "?":
		m.help, m.status = true, ""
	case "j", "down":
		m.cursor = cycled(m.cursor, 1, len(m.rows))
	case "k", "up":
		m.cursor = cycled(m.cursor, -1, len(m.rows))
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.rows) - 1
	case "enter", "l":
		m.edit()
	case "n":
		m.startNew()
	case "d":
		m.startRemove()
	case "p":
		m.startPromote()
	case "r":
		m.leader, m.status, m.alarm = "r", "", false
	}
	m.cursor = m.clamp()
	return false
}

// leaderKey takes the key after r. n renames, r refreshes, and any other
// key cancels.
func (m *model) leaderKey(key string) {
	m.leader = ""
	switch key {
	case "n":
		m.startRename()
	case "r":
		m.refresh()
	}
}

// canWrite is false, with the reason in the status, when no skill may be saved.
func (m *model) canWrite() bool {
	switch {
	case m.broken != nil:
		m.status, m.alarm = m.broken.Error(), true
	case !m.writable:
		m.status, m.alarm = "writes are off: "+m.note, true
	default:
		return true
	}
	return false
}

func (m *model) selected() (string, bool) {
	if len(m.rows) == 0 {
		m.status, m.alarm = "no skills", false
		return "", false
	}
	return m.rows[m.clamp()], true
}

func (m *model) startNew() {
	if !m.canWrite() {
		return
	}
	name := ""
	m.naming, m.renameFrom, m.newTier, m.status, m.alarm = &name, "", tierPublic, "", false
}

// startRename asks for a new name of the selected skill. The field starts
// as the current name.
func (m *model) startRename() {
	if !m.canWrite() {
		return
	}
	name, ok := m.selected()
	if !ok {
		return
	}
	typed := name
	m.renameFrom, m.naming, m.status, m.alarm = name, &typed, "", false
}

// startPromote asks for the name of the private skill to promote.
func (m *model) startPromote() {
	if !m.canWrite() {
		return
	}
	name := ""
	m.naming, m.renameFrom, m.promoting, m.status, m.alarm = &name, "", true, "", false
}

// closePrompt closes the name prompt.
func (m *model) closePrompt() {
	m.naming, m.renameFrom, m.promoting = nil, "", false
}

// typeName edits the name after n, rn, or p. Enter checks it, and a
// rejected name stays in the field with the reason. Tab switches the tier
// of a new skill. Esc cancels.
func (m *model) typeName(key string) {
	name := *m.naming
	switch {
	case key == "esc" || key == "ctrl+c":
		m.closePrompt()
		m.status, m.alarm = "", false
	case key == "enter":
		m.submitName(name)
	case key == "tab" && m.renameFrom == "" && !m.promoting:
		m.newTier = m.newTier.other()
	case key == "backspace":
		if name != "" {
			name = name[:len(name)-1]
		}
	case len(key) == 1 && key[0] >= ' ' && key[0] <= '~' && len(name) < maxName+1:
		name += key
	}
	if m.naming != nil {
		*m.naming = name
	}
}

func (m *model) submitName(name string) {
	switch {
	case m.promoting:
		m.preview(name)
	case m.renameFrom != "":
		m.rename(name)
	default:
		m.create(name)
	}
}

// checkName is nil for a name that a skill of tier t may take. A public
// skill holds its name in both tiers.
func (m *model) checkName(name string, t tier) error {
	if err := validName(name); err != nil {
		return err
	}
	if _, err := os.Lstat(m.repo.skillDir(name)); err == nil {
		if t == tierPrivate {
			return fmt.Errorf("%s is a public skill; a private skill cannot take its name", name)
		}
		return fmt.Errorf("%s already exists", name)
	}
	return nil
}

// validName is nil for a name the name rules allow.
func validName(name string) error {
	if name == "" {
		return errors.New("type a name")
	}
	if len(name) > maxName {
		return fmt.Errorf("a name is at most %d characters", maxName)
	}
	if !namePat.MatchString(name) {
		return errBadName
	}
	return nil
}

// create opens an empty SKILL.md in a draft outside the checkout, and has
// c3po save whatever vim saved unless the file was left empty.
func (m *model) create(name string) {
	t := m.newTier
	if err := m.checkName(name, t); err != nil {
		m.status, m.alarm = err.Error(), true
		return
	}
	m.closePrompt()
	vim, err := m.lookVim()
	if err != nil {
		m.status, m.alarm = errNoVim.Error(), true
		return
	}
	path, err := stage(m.stageRoot, name, "")
	if err != nil {
		m.status, m.alarm = err.Error(), true
		return
	}
	if err := m.openVim(vim, path); err != nil {
		m.status, m.alarm = "vim: "+err.Error(), true
	}
	if body, err := os.ReadFile(path); err != nil || len(bytes.TrimSpace(body)) == 0 {
		unstage(path)
		m.status, m.alarm = name+" was empty; nothing added", false
		return
	}
	m.save(name, t, path, "Add "+name)
}

// edit opens a draft of the selected skill in vim and has c3po save it
// when SKILL.md changed.
func (m *model) edit() {
	name, ok := m.selected()
	if !ok || !m.canWrite() {
		return
	}
	vim, err := m.lookVim()
	if err != nil {
		m.status, m.alarm = errNoVim.Error(), true
		return
	}
	path, err := stage(m.stageRoot, name, m.repo.skillDir(name))
	if err != nil {
		m.status, m.alarm = err.Error(), true
		return
	}
	before, _ := os.ReadFile(path)
	if err := m.openVim(vim, path); err != nil {
		m.status, m.alarm = "vim: "+err.Error(), true
	}
	after, _ := os.ReadFile(path)
	if bytes.Equal(before, after) {
		unstage(path)
		m.status, m.alarm = "no change to "+name, false
		return
	}
	m.save(name, tierPublic, path, "Update "+name)
}

func (m *model) startRemove() {
	name, ok := m.selected()
	if !ok || !m.canWrite() {
		return
	}
	m.removing, m.status, m.alarm = name, "", false
}

// answer takes the key after d. Only y removes the skill.
func (m *model) answer(key string) {
	name := m.removing
	m.removing = ""
	if key != "y" {
		m.status, m.alarm = "kept "+name, false
		return
	}
	m.write(name, tierPublic, "Remove "+name, removeArgs(name, m.repo.dir))
}

// rename has c3po move the selected skill to name. The same name writes
// nothing. A rejected name stays in the field.
func (m *model) rename(name string) {
	from := m.renameFrom
	if name == from {
		m.closePrompt()
		m.status, m.alarm = "no change to "+from, false
		return
	}
	if err := m.checkName(name, tierPublic); err != nil {
		m.status, m.alarm = err.Error(), true
		return
	}
	m.closePrompt()
	message := "Rename " + from + " to " + name
	m.write(name, tierPublic, message, renameArgs(from, name, m.repo.dir))
}

// save has c3po save the draft at path in tier t. The draft goes once c3po
// took it. A refused save keeps it and says where it is.
func (m *model) save(name string, t tier, path, message string) {
	dir := filepath.Dir(path)
	if !m.write(name, t, message, saveArgs(t, name, dir, m.repo.dir)) {
		m.status += "; draft kept at " + dir
		return
	}
	unstage(path)
}

// write runs one c3po skill write and reloads onto stay. c3po commits and
// pushes a public skill; HEAD moving is how the screen knows it committed.
// Only a pushed public commit is installed for every host, and only then
// does the status say pushed. write is false when c3po wrote nothing.
func (m *model) write(stay string, t tier, message string, args []string) bool {
	ctx := context.Background()
	before := m.repo.head(ctx)
	m.busy("saving " + message)
	_, err := m.c3po(ctx, args...)
	m.reload(stay)
	moved := m.repo.head(ctx) != before
	switch {
	case err != nil && moved:
		m.status, m.alarm = message+" is committed, push failed: "+err.Error(), true
		m.note = "unpushed commits; push failed"
		return true
	case err != nil:
		m.status, m.alarm = message+" failed: "+err.Error(), true
		return false
	case t == tierPrivate:
		m.status, m.alarm = "saved "+message+" as a private skill", false
		return true
	case !moved:
		m.status, m.alarm = "nothing to commit for "+stay, false
		return true
	}
	m.install(ctx, message)
	return true
}

// preview asks c3po for the diff that promoting the private skill name
// would make. c3po writes nothing for it. The diff stays on screen until
// the operator answers.
func (m *model) preview(name string) {
	if err := validName(name); err != nil {
		m.status, m.alarm = err.Error(), true
		return
	}
	if _, err := os.Lstat(m.repo.skillDir(name)); err == nil {
		m.status, m.alarm = name+" is already a public skill", true
		return
	}
	m.closePrompt()
	m.busy("diffing promote " + name)
	out, err := m.c3po(context.Background(), promoteArgs(name, m.repo.dir, false)...)
	if err != nil {
		m.status, m.alarm = "promote "+name+" failed: "+err.Error(), true
		return
	}
	m.promote, m.diff, m.diffTop = name, diffLines(out), 0
	m.status, m.alarm = "", false
}

// diffKey takes a key while the promotion diff is shown. Only y promotes;
// n, esc, and h decline and write nothing.
func (m *model) diffKey(key string) {
	name := m.promote
	switch key {
	case "j", "down":
		_, end := m.diffWindow()
		if end < len(m.diff) {
			m.diffTop++
		}
	case "k", "up":
		if m.diffTop > 0 {
			m.diffTop--
		}
	case "y":
		m.promote, m.diff = "", nil
		m.write(name, tierPublic, "Promote "+name, promoteArgs(name, m.repo.dir, true))
	case "n", "esc", "h", "ctrl+c":
		m.promote, m.diff = "", nil
		m.status, m.alarm = "kept "+name+" private; nothing written", false
	}
}

// diffLines splits c3po's diff into lines a terminal paints as plain text.
func diffLines(out string) []string {
	out = strings.TrimRight(out, "\n")
	if out == "" {
		return nil
	}
	lines := strings.Split(out, "\n")
	for i, line := range lines {
		lines[i] = strings.Map(func(r rune) rune {
			if r < ' ' || r == 0x7f {
				return ' '
			}
			return r
		}, strings.ReplaceAll(line, "\t", "    "))
	}
	return lines
}

// install refreshes every host's installed plugin and checks it holds the
// skills of the commit just pushed. A failure names the host and leaves
// the commit on main.
func (m *model) install(ctx context.Context, message string) {
	want, err := m.repo.tree(ctx)
	if err != nil {
		m.status, m.alarm = message+" is on main, not installed: "+err.Error(), true
		return
	}
	var failed, names []string
	for _, h := range m.hosts {
		names = append(names, h.name)
		m.busy("installing " + message + " for " + h.name)
		if err := refreshHost(ctx, m.run, h, want); err != nil {
			failed = append(failed, h.name+": "+err.Error())
		}
	}
	if len(failed) > 0 {
		m.status, m.alarm = message+" is on main, not installed for "+strings.Join(failed, "; "), true
		return
	}
	m.status, m.alarm = "pushed "+message+"; installed for "+strings.Join(names, ", ")+"; restart them to load it", false
}

// refresh fetches and fast-forwards main, or says why it did not.
func (m *model) refresh() {
	if m.broken != nil {
		m.status, m.alarm = m.broken.Error(), true
		return
	}
	name, _ := m.current()
	m.busy("fetching")
	st := m.repo.sync(context.Background())
	m.note, m.writable = st.note, st.writable
	m.reload(name)
	m.status, m.alarm = "", false
}

func (m *model) current() (string, bool) {
	if len(m.rows) == 0 {
		return "", false
	}
	return m.rows[m.clamp()], true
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
	if m.promote != "" {
		return m.diffView()
	}
	var b strings.Builder
	title := paintStyle(styleTitle, "skills")
	if m.note != "" {
		title += "  " + paintStyle(styleMuted, truncate(m.note, m.width-8))
	}
	fmt.Fprintf(&b, "%s\n\n", title)
	switch {
	case m.broken != nil:
		b.WriteString(paintStyle(styleError, truncate(m.broken.Error(), m.width)) + "\n")
	case len(m.rows) == 0:
		b.WriteString("no skills\n")
	default:
		m.writeRows(&b)
	}
	if line, style := m.footer(); line != "" {
		fmt.Fprintf(&b, "\n%s\n", paintStyle(style, truncate(line, m.width)))
	}
	return b.String()
}

func (m *model) writeRows(b *strings.Builder) {
	start, end := m.window()
	for i := start; i < end; i++ {
		prefix, style := "  ", ""
		if i == m.clamp() {
			prefix, style = "> ", styleActive
		}
		// Every listed skill is in the public checkout.
		label := string(tierPublic)
		b.WriteString(paintStyle(style, truncate(prefix+m.rows[i], m.width-len(label)-2)))
		b.WriteString("  " + paintStyle(styleMuted, label) + "\n")
	}
}

// diffView is a window of the promotion diff and the question under it.
func (m *model) diffView() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", paintStyle(styleTitle, "promote "+m.promote))
	start, end := m.diffWindow()
	for _, line := range m.diff[start:end] {
		b.WriteString(truncate(line, m.width) + "\n")
	}
	if len(m.diff) == 0 {
		b.WriteString("no diff\n")
	}
	question := "promote " + m.promote + " to public? y/n"
	if end-start < len(m.diff) {
		question += fmt.Sprintf("  j/k scroll, %d-%d of %d", start+1, end, len(m.diff))
	}
	fmt.Fprintf(&b, "\n%s\n", paintStyle(styleActive, truncate(question, m.width)))
	return b.String()
}

// diffWindow is the diff lines that fit under the title and over the question.
func (m *model) diffWindow() (int, int) {
	rows := m.height - 4
	if m.height <= 0 || rows < 1 {
		rows = len(m.diff)
	}
	top := min(m.diffTop, max(len(m.diff)-rows, 0))
	return top, min(top+rows, len(m.diff))
}

// footer is the prompt when one is open, or else the status.
func (m *model) footer() (string, string) {
	switch {
	case m.naming != nil:
		line := m.namePrefix() + *m.naming
		if m.status != "" {
			line += "  " + m.status
		}
		return line, ""
	case m.leader == "r":
		return "n rename, r refresh", styleActive
	case m.removing != "":
		return "remove " + m.removing + "? y/n", styleActive
	case m.status == "":
		return "", ""
	case m.alarm:
		return m.status, styleError
	}
	return m.status, styleMuted
}

// blockCursor is the steady block at the end of the name being typed.
// A zero row hides the cursor.
func (m *model) blockCursor() (row, col int) {
	if m.naming == nil || m.help {
		return 0, 0
	}
	lines := strings.Split(strings.TrimSuffix(m.view(), "\n"), "\n")
	row = len(lines)
	col = len(m.namePrefix()) + len(*m.naming) + 1
	if m.width > 0 && col > m.width {
		col = m.width
	}
	if col < 1 {
		col = 1
	}
	return row, col
}

// namePrefix is the label in front of the name being typed.
func (m *model) namePrefix() string {
	switch {
	case m.promoting:
		return "promote private skill: "
	case m.renameFrom != "":
		return "rename " + m.renameFrom + ": "
	case m.newTier == tierPrivate:
		return "new private skill: "
	}
	return "new skill: "
}

func helpView() string {
	lines := []string{
		paintStyle(styleTitle, "skills"),
		"",
		"j/k    move",
		"g/G    first, last",
		"enter  edit in vim",
		"l      edit in vim",
		"n      new skill",
		"tab    public or private, while naming a new skill",
		"rn     rename skill",
		"d      remove skill",
		"p      promote a private skill, after its diff",
		"rr     fetch and fast-forward",
		"?      shortcuts",
		"h      back",
		"q      quit",
	}
	return strings.Join(lines, "\n") + "\n"
}

func (m *model) window() (int, int) {
	rows := m.height - 4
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
