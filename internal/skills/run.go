// Package skills is r2d2 skills, the screen over the skills repository. It
// keeps a clone of github.com/ryangerardwilson/skills, lists its skills, and
// creates, edits, and deletes them in vim. Each write is a c3po skills
// command, which commits and pushes a public skill to main; r2d2 then
// installs it for Grok Build, Claude Code, and Codex.
package skills

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	c3poscreen "github.com/ryangerardwilson/c3po/screen"
	"github.com/ryangerardwilson/r2d2/internal/quitcode"
	"golang.org/x/term"
)

// Help is the help for r2d2 skills.
const Help = `r2d2 skills
create, edit, and delete the shared skills for Claude Code, Grok Build, and Codex

  r2d2 skills
    open the skill list
  r2d2 skills help
    show this help

main on https://github.com/ryangerardwilson/skills is the source of truth.
The screen keeps a clone at ~/.local/share/r2d2/skills and lists each
plugins/r2d2-skills/skills/<name>/SKILL.md. On open, a missing clone is cloned,
and a clean main with no unpushed commits is fetched and fast-forwarded. A
dirty worktree, unpushed commits, or another branch is left as it is and
the screen says so. A directory that is not the skills repository is never
deleted; the screen shows an error and does not write.

n asks for a name and opens a new SKILL.md in vim. A name is lowercase
letters, digits, and hyphens, and does not start or end with a hyphen.
rn renames the selected skill. The field starts as the current name.
enter and l open the selected SKILL.md in vim. d removes the selected skill
after y. vim edits a draft outside the clone, and r2d2 runs no git for a
write: each one is a c3po command,

  c3po skills save --tier <tier> --name <name> --path <draft> --repo <clone>
  c3po skills remove --tier public --name <name> --repo <clone>
  c3po skills rename --tier public --from <old> --to <new> --repo <clone>

which commits Add, Update, Remove, or Rename <name> as Ryan Gerard Wilson
and pushes main, never with force. A failed push stays on screen and keeps
the commit, and nothing is installed. c3po refuses a write from an agent.

Each skill has a tier, public or private. The listed skills are public.
tab in the n prompt makes the new skill private. A private skill is never
written to the clone; until its store is chosen c3po refuses the save, and
the screen shows why and keeps the draft. A private skill cannot take the
name of a public one.

p asks for a private skill and shows the diff of c3po skills promote
--name <name>, which writes nothing. y runs it again with --apply; n
writes nothing.

After a push, r2d2 installs the commit for each host and checks that the
installed plugins/r2d2-skills/skills tree matches it:

  grok plugin marketplace update skills, then grok plugin update r2d2-skills
  claude plugin marketplace update skills, then claude plugin update
    r2d2-skills@skills -y
  codex plugin marketplace upgrade skills, then codex plugin add
    r2d2-skills@skills --json

The status says pushed only when all three match. A host whose command
fails, whose CLI is missing, or whose installed copy still differs is
named with its error, and the pushed commit stays on main. A running
Grok Build, Claude Code, or Codex loads the new skills after a restart.

rr fetches and fast-forwards main. r and then any other key cancels.

j and k move, g and G jump to the ends, ? shows the shortcuts, h goes
back, and q quits r2d2. A pipe prints this help.
`

// Run serves r2d2 skills. args are the arguments after the screen name.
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
		fmt.Fprint(stderr, Help)
		return 2
	}
	if !tty {
		fmt.Fprint(stdout, Help)
		return 0
	}
	code, err := show()
	if err != nil {
		fmt.Fprintf(stderr, "skills: %s\n", err.Error())
		return 1
	}
	return quitcode.Process(code)
}

// show runs the skill list until the operator quits. The terminal is
// restored before an error is printed.
func show() (int, error) {
	dir, err := defaultDir()
	if err != nil {
		return 0, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return 0, err
	}
	term, err := openTerminal()
	if err != nil {
		return 0, err
	}
	defer term.close()
	m := &model{
		repo:    &repo{dir: dir, remote: remoteURL, git: runGit},
		c3po:    runC3PO,
		hosts:   hostsFor(home, claudeConfigDir(home)),
		run:     runHost,
		lookVim: func() (string, error) { return exec.LookPath("vim") },
		openVim: func(vim, path string) error {
			return term.away(func() error { return runVim(vim, path) })
		},
	}
	if err := m.loop(term); err != nil {
		return 0, err
	}
	return m.exit, nil
}

func runVim(vim, path string) error {
	cmd := exec.Command(vim, path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func isTerminal(w any) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

func isHelp(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "--help"
}
