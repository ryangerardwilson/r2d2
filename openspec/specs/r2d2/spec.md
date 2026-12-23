# r2d2

## Purpose

r2d2 is the terminal program. Running it opens a screen menu. c3po stays the agent CLI.
## Requirements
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

### Requirement: The admin screen uses the site API

`r2d2 web` SHALL call the ryangerardwilson.com admin API. The default origin SHALL be `https://ryangerardwilson.com`. `R2D2_WEB_ORIGIN` SHALL override it. The admin API key SHALL be read with nebula `crypt` from vault Root, item `RGW_API_KEY`, unless `R2D2_WEB_TOKEN` is set. The key SHALL NOT be printed, including in an error. A non-terminal SHALL print the web help and SHALL exit 0. `r2d2 web help` SHALL exit 0 and SHALL name `:Wrap` and `RGW_API_KEY`. Extra arguments SHALL exit 2.

The screen SHALL list, create, edit, and delete essays, edit the landing page, list, create, edit, and delete pages, and list, create, and revoke API keys. It SHALL move a future essay up or down in the queue and SHALL edit the weekly publish slot. It SHALL set the portrait and the cover from a file path. It SHALL refuse to delete the pages `about`, `privacy`, and `fulfillment`.

Saving an essay, a page, or a landing field SHALL write the text the operator saved. The screen SHALL NOT call `grok` and SHALL NOT call `POST /api/v1/proof`.

While a read is in the queue, which is the API key read or a load of the essays, the landing page, the pages, or the API keys, the screen SHALL paint a moving loading mark. The frame before the first tick SHALL already say `reading the API key` or `loading`, followed by `, N more` when N more jobs wait behind it. A tick every 90 milliseconds SHALL move the mark one step, and the ticks SHALL stop when no read is in the queue. Every key SHALL keep working while the mark moves: `h` SHALL go back, `l` SHALL do what Enter does, `q` SHALL quit, and while a field is typed `h`, `l`, and `q` SHALL stay characters.

The mark SHALL be a gray track of middle dots with three bright dots that travel along it and wrap. It SHALL be painted in black, white, and gray only, with `ESC[90m`, `ESC[1;97m`, and `ESC[0m`, and the screen SHALL NOT paint SGR colors 31 to 36 or 91 to 96. The mark SHALL follow the words on the work line whenever a read is in the queue. A list the site has not answered yet SHALL show the mark in its place while a read for it, or the API key read, is in the queue: the essays, the pages, and the API keys SHALL NOT say `no essays`, `no pages`, or `no keys` then, and the landing fields SHALL show the mark where they said `loading`. A list that has arrived SHALL stay on the screen during a later read. A list that arrived empty SHALL say `no essays`, `no pages`, or `no keys`. The shortcut list SHALL NOT show the mark. `saving`, `moving`, `deleting`, and `revoking` SHALL stay plain words, and a work line with no read in the queue SHALL NOT carry an escape sequence.

#### Scenario: An essay save writes the typed text

- **GIVEN** an essay whose title is `A titel` and whose body is `This is teh body.`
- **WHEN** the essay is saved
- **THEN** the site SHALL be written with that title and body
- **AND** the screen SHALL NOT call `grok`

#### Scenario: A page save writes the typed text

- **GIVEN** a page whose title is `A titel`
- **WHEN** the page is saved
- **THEN** the site SHALL be written with that title

#### Scenario: A landing field save writes the typed text

- **GIVEN** the hero is `I write essays here, now and tehn.`
- **WHEN** the hero is saved
- **THEN** the landing page SHALL be written with that hero

#### Scenario: A link is saved as typed

- **GIVEN** a landing link field
- **WHEN** the field is saved
- **THEN** the site SHALL be written with the typed value

#### Scenario: An empty field is saved

- **GIVEN** a landing text field the operator cleared
- **WHEN** the field is saved
- **THEN** the empty value SHALL be written

#### Scenario: The first frame names the read

- **GIVEN** `R2D2_WEB_TOKEN` is not set
- **WHEN** the screen opens, before any tick
- **THEN** the frame SHALL list `Essays`
- **AND** the work line SHALL say `reading the API key`

#### Scenario: A load shows a moving mark

- **GIVEN** the essays have not been read and their load is in the queue
- **WHEN** the screen paints, and again after each of two ticks
- **THEN** the work line SHALL say `loading`
- **AND** the screen SHALL NOT say `no essays`
- **AND** the frames after the two ticks SHALL differ
- **AND** no frame SHALL carry SGR colors 31 to 36 or 91 to 96

#### Scenario: An empty list says so once it arrives

- **GIVEN** the essay load is in the queue
- **WHEN** the site answers with no essays
- **THEN** the screen SHALL say `no essays`
- **AND** the next tick SHALL NOT ask for another tick
- **AND** the frame SHALL NOT carry an escape sequence

#### Scenario: A save line stays plain

- **GIVEN** an essay save is the only job in the queue
- **WHEN** the screen paints
- **THEN** the work line SHALL say `saving`
- **AND** the frame SHALL NOT carry an escape sequence

#### Scenario: Keys move while a load is queued

- **GIVEN** the pages are on the screen and a page load is in the queue
- **WHEN** the operator presses `j` twice
- **THEN** the cursor SHALL move two rows
- **AND** the pages SHALL stay on the screen
- **AND** only one tick SHALL be in flight

### Requirement: Vim wrap is the editing view

An essay, a page, and a long landing field SHALL open in `vim -c Wrap`. The saved essay or page SHALL join wrapped lines inside a paragraph with single spaces. A blank line SHALL stay a paragraph break. The first paragraph SHALL be the title. A long landing field SHALL be stored as one paragraph.

#### Scenario: Wrapped lines become one paragraph

- **GIVEN** a vim buffer whose title lines are `A quiet` and `ending`, then a blank line, then body lines
- **WHEN** the buffer is read back
- **THEN** the title SHALL be `A quiet ending`
- **AND** the body SHALL keep a blank line between its paragraphs

### Requirement: The looptab screen calls c3po looptab
`r2d2 looptab` SHALL be implemented in r2d2 and SHALL NOT be dispatched through the c3po screen package. It SHALL list the jobs `looptab now` prints. `j` and `k` SHALL move and SHALL wrap. Enter and `l` SHALL run the selected job once with `looptab now` and that row's index. `h` SHALL leave the screen. `q` SHALL quit r2d2. `?` SHALL toggle the shortcut list, and the list and `r2d2 looptab help` SHALL NOT print shortcut text until then. `e` SHALL call the exported c3po `looptab.JobsFile`, SHALL open that file in vim, and after vim exits SHALL call `looptab.Install` and SHALL reload the job list. With no registered file, c3po SHALL create `~/.config/c3po/looptab/jobs` from its template and register it as `jobs`. When vim is not on `PATH`, the screen SHALL say `vim is not on PATH`, SHALL stay up, and SHALL NOT install. The screen SHALL NOT shell out to `c3po`, SHALL NOT write the Looptab scheduler file or name its path, and SHALL NOT create a config directory under `~/.config/r2d2`. `r2d2 looptab --resume <id>` SHALL restore the selected job through the c3po screen session. `r2d2 looptab help` SHALL name running a job and editing the jobs file. The menu line for looptab SHALL name both.

#### Scenario: e installs through c3po
- **WHEN** nothing is registered and the operator presses `e` and vim saves a job line
- **THEN** `~/.config/c3po/looptab/jobs` SHALL be registered as `jobs`
- **AND** c3po SHALL install it into the Looptab scheduler file it owns
- **AND** the job list SHALL reload

#### Scenario: Missing vim leaves the screen up
- **WHEN** vim is not on `PATH` and the operator presses `e`
- **THEN** the screen SHALL say `vim is not on PATH`
- **AND** the screen SHALL stay up and nothing SHALL be installed

#### Scenario: Help names the run and the edit
- **WHEN** the operator runs `r2d2 looptab help`
- **THEN** the command SHALL exit 0
- **AND** the text SHALL say enter runs the selected job now and `e` edits the jobs file in vim

### Requirement: r2d2 lists the skills screen

`skills` SHALL be a screen. It SHALL be listed in `screen.Screens`, the menu, and `r2d2 help`, together with the screens named in "r2d2 opens the screens". `skills` SHALL run inside r2d2 and SHALL NOT go through the c3po screen package. `screen.Own` SHALL report `skills`, and `screen.Launch` SHALL reject it. An unknown screen SHALL still exit 2.

#### Scenario: The menu lists skills

- **WHEN** the menu opens, or the operator runs `r2d2 help`
- **THEN** the screen list SHALL have a `skills` row

#### Scenario: skills runs inside r2d2

- **WHEN** the operator runs `r2d2 skills help`
- **THEN** r2d2 SHALL print the skills help without the c3po screen package
- **AND** the command SHALL exit 0

### Requirement: r2d2 lists the docs screen

`docs` SHALL be a screen, listed in `screen.Screens`, the menu, and `r2d2 help` right after `o`. `docs` SHALL run inside r2d2 and SHALL NOT go through the c3po screen package. `screen.Own` SHALL report `docs`, and `screen.Launch` SHALL reject it. `r2d2 docs help` SHALL print the keys and SHALL exit 0. An unknown extra argument SHALL exit 2.

The tree SHALL be the nebula s3 bucket `docs`, called in process through `github.com/ryangerardwilson/nebula/s3`. On open the screen SHALL make the bucket when it is missing. The object SHALL be the document. A document SHALL be only a `.md` or a `.xlsx` key, and the suffix match SHALL ignore case. A directory SHALL be the next segment of an object key. An empty directory SHALL be one marker object, `<prefix>/.dir`, which SHALL NOT be listed; a directory that holds only its marker SHALL still be listed. The screen SHALL NOT read or write `~/Documents`, SHALL NOT run a shell or `xdg-open`, and SHALL NOT add a bucket other than `docs`.

The screen SHALL paint its frame before the listing arrives. `j` and `k` SHALL move and SHALL wrap. `l` and right SHALL enter a directory or open a document. `h` and left SHALL go to the parent prefix, and at the root `h` SHALL stay. `a` SHALL ask for a document name, and SHALL refuse a name that does not end in `.md` or `.xlsx`, a name with a slash, and a name that already exists. `d` SHALL ask for one directory segment and SHALL write its marker; it SHALL refuse a slash, an empty name, and a segment that is not a legal key. `dd` SHALL delete the document, or the marker of an empty directory, and SHALL refuse a directory that still holds a document or a subdirectory. `r` SHALL rename the document or the directory with one new segment under the same rules; renaming a directory SHALL move every key under it. `m` SHALL move the document into an existing directory, or the root for an empty answer, and SHALL keep its file name. Rename and move SHALL use `Move` and SHALL NOT leave the old key. `dd`, `r`, and `m` SHALL refuse a document or directory that has unsaved local changes. `s` SHALL retry uploading unsaved local documents to nebula. `q` SHALL quit r2d2. `?` SHALL toggle the shortcut list, and while it is open `j` and `k` SHALL NOT move.

Opening a document SHALL copy it into a temp file under the system temp dir: from the pending local copy when one exists for that key, or otherwise by getting the object from nebula. A `.md` SHALL open in `$VISUAL`, then `$EDITOR`, then `vim`; a `.xlsx` SHALL open in `r2d2 xl <path>`. The screen SHALL wait. A non-zero exit SHALL leave the object and any pending local copy unchanged, SHALL remove the temp file, and SHALL say so. After a 0 exit, if the bytes did not change and no pending local copy exists, the screen SHALL remove the temp file without putting. Otherwise it SHALL put the temp file back to the same key. When the put succeeds, the screen SHALL remove any pending local copy and the temp file. When the put fails, the screen SHALL persist the edited file under `<data>/r2d2/docs/pending/<key>`, where `<data>` is `$XDG_DATA_HOME` when absolute and `~/.local/share` otherwise, SHALL remove the temp file only after that local copy is written, and SHALL keep the temp file and report its path if local persistence also fails. A failed get SHALL NOT create an object.

Pending unsaved documents SHALL be marked in the listing (both the document and any ancestor directory) and their count SHALL be shown in the header. Pending documents and their directories SHALL stay navigable even when remote listing fails offline. The screen SHALL automatically attempt to sync pending documents to nebula on open and periodically while open, and on demand with `s`, removing each local pending copy once its put succeeds.

#### Scenario: The menu lists docs

- **WHEN** the menu opens, or the operator runs `r2d2 help`
- **THEN** the screen list SHALL have a `docs` row after `o`

#### Scenario: A name that is not a document is refused

- **WHEN** the operator presses `a` and types `notes.txt`
- **THEN** the screen SHALL say the name must end in `.md` or `.xlsx`
- **AND** no object SHALL be put

#### Scenario: A directory marker is not a document

- **GIVEN** the bucket holds only `taxes/.dir`
- **WHEN** the root is listed
- **THEN** the listing SHALL show the directory `taxes`
- **AND** inside `taxes` the listing SHALL be empty

#### Scenario: A saved markdown file is put back

- **GIVEN** the bucket holds `notes.md`
- **WHEN** the operator opens it and the editor writes new text and exits 0
- **THEN** the object `notes.md` SHALL hold that text
- **AND** the temp file SHALL be gone

#### Scenario: An offline save keeps edits locally and syncs when online

- **GIVEN** the bucket holds `notes.md`
- **WHEN** the operator opens it, edits it, exits 0, and nebula is unreachable
- **THEN** the edited bytes SHALL be persisted under `<data>/r2d2/docs/pending/notes.md`
- **AND** the screen SHALL mark `notes.md` as unsaved and say how to retry
- **WHEN** the operator re-opens `notes.md` while still offline
- **THEN** the editor SHALL open with the local unsaved bytes instead of failing on get
- **WHEN** nebula becomes reachable again and sync runs (on open, retry tick, or `s`)
- **THEN** the object `notes.md` in nebula SHALL hold the edited bytes
- **AND** the pending local file SHALL be removed

#### Scenario: Unsaved documents block destructive mutations until synced

- **GIVEN** `taxes/plan.md` has unsaved local edits
- **WHEN** the operator attempts `dd`, `r`, or `m` on `plan.md` or `dd`/`r` on `taxes`
- **THEN** the operation SHALL be refused with a message naming unsaved changes
- **AND** the pending local file SHALL remain intact

### Requirement: r2d2 lists the books screen

`books` SHALL be a screen, listed in `screen.Screens`, the menu, and `r2d2 help` right after `docs`. `books` SHALL run inside r2d2 and SHALL NOT go through the c3po screen package. `screen.Own` SHALL report `books`, and `screen.Launch` SHALL reject it. `r2d2 books help` SHALL print the keys and SHALL exit 0. An unknown extra argument SHALL exit 2.

The tree SHALL be the nebula s3 bucket `books`, called in process through `github.com/ryangerardwilson/nebula/s3`. On open the screen SHALL make the bucket when it is missing. The object SHALL be the book. A book SHALL be only a `.pdf` key, and the suffix match SHALL ignore case. A directory SHALL be the next segment of an object key. The screen SHALL NOT read or write `~/Books`. Opening a book SHALL get the object into a temp file and SHALL open it in zathura. The temp file SHALL be removed after zathura exits.

#### Scenario: The menu lists books

- **WHEN** the menu opens, or the operator runs `r2d2 help`
- **THEN** the screen list SHALL have a `books` row after `docs`

### Requirement: r2d2 l337 browses and edits shared cross-agent memory

`r2d2` SHALL include `l337` in its screen menu and CLI dispatch, calling `github.com/ryangerardwilson/l337/memory` in process. Without a terminal or with `help`, `r2d2 l337` SHALL print its help and exit 0.

#### Scenario: r2d2 l337 help prints screen usage

- **GIVEN** `r2d2 l337 help` is invoked without a terminal
- **WHEN** `cli.Run` dispatches `l337`
- **THEN** it MUST exit 0 and describe `r2d2 l337`

