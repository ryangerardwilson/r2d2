## Why

On the web screen, `q` goes back and `q` on its menu quits only that screen. The same key should quit r2d2 everywhere, and `h` should go back. The screen menu opens a row with Enter and has no key that does the same.

## What Changes

- `h` goes back one level on the r2d2 screens. On the screen menu it does nothing.
- `l` opens or runs the selected row, the same as Enter.
- `q` quits r2d2. A screen the menu opened exits with a status the menu treats as quit, so the menu closes too. `h` exits 0 and the menu stays.
- Shortcut lists and help text name `h` back, `l` open, and `q` quit.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `r2d2`: menu, web, and looptab keys.
- `health`: `h` leaves the screen and `q` quits r2d2.
- `skills-screen`: `h` leaves, `l` edits, and `q` quits r2d2.
- `rec-screen`: `h` leaves the camera running, `l` runs the row, and `q` quits r2d2.

## Impact

- r2d2 menu, web, health, looptab, skills, and rec.
- Screens that run through the c3po screen package keep that package's keys. Slack `h` and `l` still switch workspace.
- The unarchived change `screens-paint-first-and-read-keep` keeps the new looptab keys, so a later archive does not put `q` back as the only leave key.

## Non-goals

- Changing cyclotree, l, o, tunnel, gdrive, pass, deport, xl, or slack.
- Archiving `screens-paint-first-and-read-keep`.
- The skills screen's grok refresh.
