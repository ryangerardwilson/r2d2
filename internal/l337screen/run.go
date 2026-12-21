package l337screen

import (
	"fmt"
	"io"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	c3poscreen "github.com/ryangerardwilson/c3po/screen"
	"github.com/ryangerardwilson/l337/memory"
	"github.com/ryangerardwilson/r2d2/internal/quitcode"
	"golang.org/x/term"
)

// Help is the help text for r2d2 l337.
const Help = `r2d2 l337
shared cross-agent memory across Claude Code, Codex, Grok Build, and Antigravity

  r2d2 l337
    open the memory browser
  r2d2 l337 help
    show this help

Keys:
  j / k        move down / up
  enter / l    edit selected Markdown memory in $VISUAL / $EDITOR / vim
  n            add a new global note in vim
  d            delete selected entry (press y to confirm)
  s            sync with nebula s3 bucket l337
  H            run background harvest across agent transcripts
  D            run dream consolidation on the selected scope
  ?            toggle shortcuts
  q            quit r2d2
`

// Run serves r2d2 l337.
func Run(args []string, stdout, stderr io.Writer) int {
	return run(args, stdout, stderr, isTerminal(os.Stdin) && isTerminal(stdout))
}

func run(args []string, stdout, stderr io.Writer, tty bool) int {
	_, rest, err := c3poscreen.TakeResume(args)
	if err != nil {
		fmt.Fprint(stderr, Help)
		return 2
	}
	if len(rest) == 1 && isHelp(rest[0]) {
		fmt.Fprint(stdout, Help)
		return 0
	}
	if len(rest) != 0 {
		fmt.Fprintf(stderr, "l337: unknown argument %q\n", rest[0])
		fmt.Fprint(stderr, Help)
		return 2
	}
	if !tty {
		fmt.Fprint(stdout, Help)
		return 0
	}
	cfg, err := memory.LoadConfig()
	if err != nil {
		fmt.Fprintf(stderr, "l337: %v\n", err)
		return 1
	}
	eng, err := memory.Open(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "l337: %v\n", err)
		return 1
	}
	defer eng.Close()

	m := newModel(eng)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithInput(os.Stdin), tea.WithOutput(stdout))
	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintf(stderr, "l337: %v\n", err)
		return 1
	}
	if fm, ok := finalModel.(model); ok {
		return quitcode.Process(fm.exitCode)
	}
	return 0
}

func isHelp(word string) bool {
	return word == "help" || word == "-h" || word == "--help"
}

func isTerminal(v any) bool {
	f, ok := v.(*os.File)
	return ok && f != nil && term.IsTerminal(int(f.Fd()))
}
