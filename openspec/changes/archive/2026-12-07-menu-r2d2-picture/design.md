## Context

The menu already draws a droid above the screen list and blinks one character. The replacement picture is wider in height and uses I, J, L, and O as part of the drawing. A Go raw string cannot hold the backticks in the picture, so each line is a quoted string.

## Goals / Non-Goals

### Goals

- Show the 24-line picture, centered, drawn from the top, with the O blinking.
- Keep the dome bright and the body gray. The dome is the first six lines, through the eye.

### Non-Goals

- No new layout. A short terminal still drops picture lines from the bottom so the version block and the screen list fit.

## Decisions

- The eye stays one character, O, so the blink still changes only that character's paint.
- The letters are allowed because they are the drawing. The view still must not contain `quit`, `j/k`, or `musica`.

## Risks / Trade-offs

- On a short terminal the feet are the lines that drop. The screen list stays.

## Migration Plan

- Archive this change after the menu tests pass. Leave `screens-paint-first-and-read-keep` unarchived.

## Open Questions

None.
