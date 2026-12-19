// Package books is r2d2 books, a navigator over Ryan's books. The tree is
// the nebula s3 bucket books: each object is a PDF, and a directory is the
// next segment of a key. Nothing is kept under ~/Books.
package books

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	c3poscreen "github.com/ryangerardwilson/c3po/screen"
	"github.com/ryangerardwilson/r2d2/internal/quitcode"
	"golang.org/x/term"
)

const Help = `r2d2 books
Ryan's books, kept in the nebula s3 bucket books

  r2d2 books
    open the navigator
  r2d2 books help
    show this help

A book is a .pdf file; the suffix match ignores case. The object in the
bucket is the book, and nothing is kept under ~/Books. A directory is the
next segment of a key.

  j / k        move, and wrap
  l / right    enter the directory, or open the book
  h / left     parent directory; at the root h stays
  ?            show or hide the shortcuts
  q            quit r2d2

Opening a book gets it into a temp file and opens it in zathura. The temp
file is removed after zathura exits.
`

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
		fmt.Fprintf(stderr, "books: unknown argument %q\n", rest[0])
		fmt.Fprint(stderr, Help)
		return 2
	}
	if !tty {
		fmt.Fprint(stdout, Help)
		return 0
	}
	code, err := show()
	if err != nil {
		fmt.Fprintf(stderr, "books: %s\n", err.Error())
		return 1
	}
	return quitcode.Process(code)
}

func show() (int, error) {
	term, err := openTerminal()
	if err != nil {
		return 0, err
	}
	defer term.close()
	m := newModel()
	m.run = func(cmd *exec.Cmd) error {
		return term.away(func() error {
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			return cmd.Run()
		})
	}
	if err := m.loop(term); err != nil {
		return 0, err
	}
	return m.exit, nil
}

func viewerCommand(path string) *exec.Cmd {
	return exec.Command("zathura", path)
}

func isTerminal(w any) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

func isHelp(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "--help"
}
