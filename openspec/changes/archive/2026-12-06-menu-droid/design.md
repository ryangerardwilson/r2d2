## Context

`internal/menu` is a Bubble Tea model that lists `screen.Screens`. Its `Init` returned nil and its view was a title and the rows. The web comet in `internal/web/comet.go` already paints with muted `\x1b[90m`, active `\x1b[1;97m`, and reset `\x1b[0m`, and no screen uses lipgloss.

## Goals / Non-Goals

**Goals:** a droid that loads in and then blinks without ever blocking a key; versions and hardware read once off the key loop; screen rows that stay plain text for the tests and for the eye.

**Non-Goals:** color, a refresh of the facts, any change to the keys or the screen list.

## Decisions

- **One tick message, one chain.** `Init` batches one `droidTick` and the facts command. Each `droidTick` returns the next tick, 70 ms while lines remain and 420 ms once the figure is whole. Keys never return a tick, so a key cannot start a second chain, and a key that returns nil leaves the tick in flight alone. Enter and `l` return the `tea.ExecProcess` command alone; while the screen runs, the pending tick waits and the chain resumes when the menu returns.
- **The blink is paint only.** The photoreceptor is the one `@` on its line; the blink switches its sequence between active and muted, so the text without escapes never changes once the figure is whole.
- **Readers are variables.** `firstLine` (look up on `PATH`, run with a 2 second context and a short `WaitDelay`, return the first line) and `readFile` are package variables that the tests replace, so no menu test runs a real binary or reads this machine.
- **Version rows drop the binary's own name** when its first line starts with it, as `c3po version` prints `c3po 0.5.0+…`.
- **The update date comes from the pacman log text.** The last `upgraded`, `downgraded`, `installed`, or `reinstalled omarchy (…)` line gives the date and the version after `->`.
- **Fitting.** With the height known, the droid keeps at most `height - rest - 2` lines, where `rest` is the version block, its blank line, the rows, and the status, and the two are the droid's blank line and the final newline that Bubble Tea counts as a line.

## Risks / Trade-offs

- `c3po version` runs the installed c3po binary to show what is installed. It only reads a version and is not a c3po operation, so the in-process rule for operations still holds.
- A slow binary delays only its own row, by at most 2 seconds; the facts arrive together in one message.
