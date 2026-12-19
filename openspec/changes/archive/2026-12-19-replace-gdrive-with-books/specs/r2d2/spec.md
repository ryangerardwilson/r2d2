## MODIFIED Requirements

### Requirement: r2d2 opens the screens

The module SHALL build one command, `r2d2`. On a terminal, `r2d2` with no arguments SHALL open a screen menu and SHALL NOT print the text help. `j` and `k` SHALL move the cursor and SHALL wrap. On the last screen, `j` SHALL move to the first screen. On the first screen, `k` SHALL move to the last screen. Enter and `l` SHALL open the selected screen. `h` SHALL do nothing on the menu. `q` SHALL quit r2d2. The menu and `r2d2 web` SHALL NOT write shortcut text until the operator presses `?`. `?` SHALL toggle that list, and a second `?` SHALL hide it. While the list is open, `j` and `k` SHALL NOT move. When stdout is not a terminal, `r2d2` with no arguments SHALL print the screen list and SHALL exit 0. `r2d2 help` SHALL print that same list and SHALL exit 0. The screens SHALL be `web`, `cyclotree`, `l`, `o`, `docs`, `books`, `tunnel`, `pass`, `deport`, `xl`, `looptab`, `slack`, `health`, and `rec`. `r2d2 version` SHALL print a line that starts with `r2d2 `. An unknown screen SHALL exit 2 and SHALL name that screen. `web`, `docs`, `books`, `looptab`, `health`, and `rec` SHALL run inside r2d2. Every other screen SHALL run inside r2d2 through the c3po screen package, with the remaining arguments, including `--resume`. `musica` SHALL NOT be a screen, and the menu SHALL NOT list it. `r2d2 musica` SHALL still run inside r2d2 and SHALL NOT exit as an unknown screen: with no further arguments it SHALL show the Tesseract Musica center through the launcher's `open.sh musica`, and with arguments it SHALL call the musica `player` package. r2d2 SHALL NOT exec `c3po tui`.

Above the screen list, the menu SHALL draw the R2-D2 picture: a domed head, one round photoreceptor drawn as O, a barrel body with panel lines, and three feet. The picture SHALL be 24 lines, and its longest line SHALL be 32 runes. The letters in the picture SHALL be only I, J, L, and O, which draw the feet and the photoreceptor. The droid and the main menu view SHALL NOT contain `quit`, `j/k`, or `musica`. The droid SHALL load in: every 70 ms one more line SHALL appear, from the top down, until the figure is whole. When the figure is whole the tick SHALL stop. The draw SHALL NOT restart. Keys SHALL stay live during the draw. A key SHALL NOT start a tick, and a key that does nothing SHALL NOT stop the tick in flight. Enter and `l` SHALL return only the command that opens the screen; `q`, `ctrl+c`, `esc` with the shortcuts closed, and a screen that exits with the app-quit status SHALL return only the quit.

The menu SHALL paint in black, white, and gray only, with the web comet's sequences: muted `\x1b[90m`, active `\x1b[1;97m`, and reset `\x1b[0m`. It SHALL NOT use SGR 31 to 36 or 91 to 96. Every line of the figure SHALL be the same bright white, `\x1b[1;97m`. Each screen row SHALL be plain text with no escape sequence: two spaces, or `> ` on the selected row, then the screen's line. The droid SHALL be centered in the terminal width, every line by the same indent so the figure keeps its shape; before the menu knows the width it SHALL have no indent. When the height is known and the droid, the version block, and the screen list would not fit, droid lines SHALL drop from the bottom until the version block and the list fit. A terminal too short for any droid line SHALL show no droid and SHALL still show the list. While the shortcut list is open, the view SHALL be only the shortcut text, with no droid and no screen list.

Under the droid and above the screen list, the menu SHALL show a dim block, centered as a block, with one row per fact: `r2d2` from the version stamped into the binary, `c3po`, `nebula`, and `tesseract` from the first line of each binary's `version` command, `omarchy` from the first line of `omarchy-version`, `updated` with the date and the landed version of the last `omarchy` package change in `/var/log/pacman.log`, and `hardware` with the vendor and product, the first CPU model, and the memory in whole gigabytes. r2d2 SHALL NOT exec itself for its own version, so that row SHALL be on the first frame. The other facts SHALL be read once, in the background, with a 2 second timeout per command, looking each binary up on `PATH`; the menu SHALL NOT wait for them. A missing binary, a failed command, or an unreadable file SHALL leave its row out, and a `tesseract` line that contains `valid shape` or is longer than 80 runes SHALL count as missing. The `updated` row SHALL come from the log text, not the file's modification time. The hardware row SHALL drop `(R)` and `(TM)`. The menu SHALL NOT show a machine id, a serial number, a token, or a key.

On `r2d2 web`, `j` and `k` SHALL wrap each list: the section menu, the essays, the landing fields, the pages, the API keys, and the schedule fields. On the last row, `j` SHALL move to the first row. On the first row, `k` SHALL move to the last row. An empty list SHALL leave the cursor in place. While the shortcut list is open, `j` and `k` SHALL NOT move.

On a screen r2d2 implements, `h` SHALL go back one level and `q` SHALL quit r2d2. `l` SHALL do what Enter does on that screen. The screen menu has no level above it, so `h` SHALL do nothing there. A screen the menu opened SHALL exit 0 for `h`, and the menu SHALL stay. That screen SHALL exit with the app-quit status for `q`, and the menu SHALL quit. On `r2d2 web`, `h` from a section SHALL return to the web section menu, and `h` from that menu SHALL return to the screen menu. `q` on a web section, on the web section menu, and while web shortcuts are open SHALL quit r2d2. While a field is being typed, `h`, `l`, and `q` SHALL be characters in that field. `ctrl+c` SHALL leave the current screen. Screens that run through the c3po screen package keep that package's keys.

#### Scenario: h goes back and l opens

- **WHEN** the operator presses `h` on a web section
- **THEN** the web section menu SHALL show
- **WHEN** the operator presses `l` on the screen menu
- **THEN** the selected screen SHALL open
- **WHEN** the operator presses `q` on a screen the menu opened
- **THEN** the menu SHALL quit

#### Scenario: A terminal opens the menu

- **WHEN** the operator runs `r2d2` on a terminal
- **THEN** a screen menu SHALL open
- **AND** the menu SHALL list every screen
- **AND** `j` and `k` SHALL move
- **AND** Enter and `l` SHALL open the selected screen
- **AND** `h` SHALL leave the menu open
- **AND** `q` SHALL quit r2d2

#### Scenario: The menu hides shortcuts until question mark

- **WHEN** the menu opens
- **THEN** the view SHALL NOT contain shortcut text
- **AND** `?` SHALL show the shortcut list
- **AND** a second `?` SHALL hide that list

#### Scenario: The web screen hides shortcuts until question mark

- **WHEN** `r2d2 web` is showing a screen
- **THEN** the view SHALL NOT contain shortcut text
- **AND** `?` SHALL show the shortcuts for that screen
- **AND** a second `?` SHALL hide that list

#### Scenario: Help names the admin screen

- **WHEN** the operator runs `r2d2 help`, or runs `r2d2` when stdout is not a terminal
- **THEN** the command SHALL exit 0
- **AND** the text SHALL name `r2d2 web`, `r2d2 slack`, `:Wrap`, `nebula crypt`, and a flowing paragraph

#### Scenario: An unknown screen is rejected

- **WHEN** the operator runs `r2d2 nlp`
- **THEN** the command SHALL exit 2
- **AND** the text SHALL say the screen is unknown

#### Scenario: An older screen keeps its arguments

- **WHEN** the operator runs `r2d2 o help`
- **THEN** the command SHALL exit 0
- **AND** the text SHALL name `r2d2 o`
- **AND** `r2d2 o --resume <id>` SHALL pass `--resume` and that id to the screen

#### Scenario: The menu wraps

- **WHEN** the menu cursor is on `web`
- **AND** the operator presses `k`
- **THEN** the cursor SHALL be on `skills`, the last screen
- **AND** `j` SHALL move it back to `web`

#### Scenario: An admin list wraps

- **GIVEN** the essay list has two essays and the cursor is on the last
- **WHEN** the operator presses `j`
- **THEN** the cursor SHALL be on the first essay
- **AND** `k` SHALL move it back to the last essay

#### Scenario: The menu does not list musica

- **WHEN** the menu opens, or the operator runs `r2d2 help`
- **THEN** the screen list SHALL NOT have a `musica` row
- **AND** the help SHALL still name `r2d2 musica`

#### Scenario: musica runs without being a screen

- **GIVEN** `musica` is not a screen
- **WHEN** the operator runs `r2d2 musica help`
- **THEN** r2d2 SHALL call `player.Run` in process
- **AND** the command SHALL exit 0
- **AND** the text SHALL NOT say the screen is unknown

#### Scenario: The droid draws from the dome

- **GIVEN** the menu has drawn no droid line
- **WHEN** two 70 ms ticks arrive
- **THEN** the two views SHALL differ
- **AND** both SHALL start with the first line of the droid
- **AND** neither SHALL contain SGR 31 to 36 or 91 to 96
- **AND** every screen row SHALL be plain text

#### Scenario: The finished droid blinks only its photoreceptor

- **GIVEN** every droid line is drawn
- **WHEN** the next tick arrives
- **THEN** the view SHALL be unchanged
- **AND** every line of the figure SHALL be the same bright white
- **AND** the menu SHALL NOT ask for another tick

#### Scenario: Keys stay live while the droid draws

- **GIVEN** a draw tick is in flight
- **WHEN** the operator presses `j`
- **THEN** the cursor SHALL move
- **AND** the key SHALL return no command
- **WHEN** the operator presses `h`
- **THEN** the key SHALL return no command and the menu SHALL stay

#### Scenario: The menu shows versions and hardware

- **GIVEN** the facts name c3po, nebula, tesseract, omarchy, an update date, and the hardware
- **WHEN** the menu draws
- **THEN** each of those rows and the r2d2 version SHALL be visible
- **AND** the view SHALL NOT contain `quit` or `j/k`

#### Scenario: A missing fact is left out

- **GIVEN** `tesseract version` prints a line that contains `valid shape` and `nebula` is not on `PATH`
- **WHEN** the facts are read
- **THEN** the menu SHALL show no `tesseract` row and no `nebula` row
- **AND** the r2d2 row and the screen list SHALL still show

#### Scenario: A short terminal drops the droid first

- **GIVEN** the terminal height is known
- **WHEN** the droid, the version block, and the screen list do not fit
- **THEN** droid lines SHALL drop from the bottom until the rest fits
- **AND** a terminal too short for any droid line SHALL still show the screen list

## ADDED Requirements

### Requirement: r2d2 lists the books screen

`books` SHALL be a screen, listed in `screen.Screens`, the menu, and `r2d2 help` right after `docs`. `books` SHALL run inside r2d2 and SHALL NOT go through the c3po screen package. `screen.Own` SHALL report `books`, and `screen.Launch` SHALL reject it. `r2d2 books help` SHALL print the keys and SHALL exit 0. An unknown extra argument SHALL exit 2.

The tree SHALL be the nebula s3 bucket `books`, called in process through `github.com/ryangerardwilson/nebula/s3`. On open the screen SHALL make the bucket when it is missing. The object SHALL be the book. A book SHALL be only a `.pdf` key, and the suffix match SHALL ignore case. A directory SHALL be the next segment of an object key. The screen SHALL NOT read or write `~/Books`. Opening a book SHALL get the object into a temp file and SHALL open it in zathura. The temp file SHALL be removed after zathura exits.

#### Scenario: The menu lists books

- **WHEN** the menu opens, or the operator runs `r2d2 help`
- **THEN** the screen list SHALL have a `books` row after `docs`
