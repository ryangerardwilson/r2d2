## Context

The figure used bright white for the dome and gray for the body. The eye blinked between those two.

## Decisions

- One sequence, `\x1b[1;97m`, paints every line of the figure.
- The tick that reveals the last line does not schedule another tick.

## Non-Goals

The version block keeps `\x1b[90m`.
