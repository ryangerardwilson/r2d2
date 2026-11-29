## MODIFIED Requirements

### Requirement: The admin screen uses the site API

`r2d2 web` SHALL call the ryangerardwilson.com admin API. The default origin SHALL be `https://ryangerardwilson.com`. `R2D2_WEB_ORIGIN` SHALL override it. The admin API key SHALL be read with nebula `crypt` from vault Root, item `RGW_API_KEY`, unless `R2D2_WEB_TOKEN` is set. The key SHALL NOT be printed, including in an error. The screen SHALL paint before it reads the key, and SHALL read it in the background with a timeout. A non-terminal SHALL print the web help and SHALL exit 0. `r2d2 web help` SHALL exit 0 and SHALL name `:Wrap` and `RGW_API_KEY`. Extra arguments SHALL exit 2.

The screen SHALL list, create, edit, and delete essays, edit the landing page, list, create, edit, and delete pages, and list, create, and revoke API keys. It SHALL move a future essay up or down in the queue and SHALL edit the weekly publish slot. It SHALL set the portrait and the cover from a file path. It SHALL refuse to delete the pages `about`, `privacy`, and `fulfillment`.

While a request runs, every key SHALL keep working: navigation moves at once, and writes join one queue that the screen sends in order. A move, a delete, or a field edit SHALL show at once as pending on the list the site last answered; the site's answer, from the write's own response when it carries the list, SHALL replace that list whole, and a failure SHALL drop the pending change and show the error. The screen SHALL NOT edit its copy of the site's list.

Saving an essay, a page, or a landing text field SHALL proofread that text with the `grok` command before writing the site. The command SHALL correct obvious spelling and grammar and SHALL keep the author's voice, meaning, markdown, paragraph breaks, names, and punctuation habits. It SHALL leave a clear sentence alone. The corrected text SHALL be what is saved. The screen SHALL NOT call `POST /api/v1/proof`. A URL, a portrait path, a cover path, a photo upload, the weekly slot, and an API key SHALL NOT be sent to `grok`. An empty text field SHALL be saved without calling `grok`. When `grok` is missing, times out, exits non-zero, or returns text that blanks a non-empty field or fills an empty field, the site SHALL NOT be written and the status SHALL say the version was not saved. While that proofread runs, the screen SHALL say `proofreading` and a white mark SHALL travel through that gray line. The mark SHALL stop when the proofread ends.

#### Scenario: An essay save proofreads with grok

- **GIVEN** an essay whose title is `A titel` and whose body is `This is teh body.`
- **WHEN** the essay is saved and grok returns title `A title` and body `This is the body.`
- **THEN** the site SHALL be written with that corrected title and body
- **AND** the screen SHALL NOT call `POST /api/v1/proof`

#### Scenario: A page save proofreads with grok

- **GIVEN** a page whose title is `A titel`
- **WHEN** the page is saved and grok returns title `A title`
- **THEN** the site SHALL be written with the corrected title

#### Scenario: A landing field save proofreads with grok

- **GIVEN** the hero is `I write essays here, now and tehn.`
- **WHEN** the hero is saved and grok returns `I write essays here, now and then.`
- **THEN** the landing page SHALL be written with that hero

#### Scenario: The proofread keeps the author's voice

- **WHEN** an essay is saved
- **THEN** the grok command SHALL be told to correct obvious spelling and grammar, keep the author's voice, and leave a clear sentence alone

#### Scenario: A link is saved as typed

- **GIVEN** a landing link field
- **WHEN** the field is saved
- **THEN** the site SHALL be written with the typed value
- **AND** `grok` SHALL NOT be run

#### Scenario: A failed proofread does not save

- **GIVEN** grok fails or is not on PATH
- **WHEN** an essay is saved
- **THEN** the essay SHALL NOT be written
- **AND** the status SHALL say this version was not saved

#### Scenario: An empty field skips grok

- **GIVEN** a landing text field the operator cleared
- **WHEN** the field is saved
- **THEN** the empty value SHALL be written
- **AND** `grok` SHALL NOT be run

#### Scenario: The proofread line moves

- **GIVEN** an essay save is waiting on grok
- **WHEN** a later frame is painted
- **THEN** the line SHALL still say `proofreading`
- **AND** the later frame SHALL differ from the first
- **AND** the color SHALL be black, white, or gray

#### Scenario: The proofread mark stops

- **GIVEN** the proofreading mark is on screen
- **WHEN** the proofread ends
- **THEN** the mark SHALL stop

### Requirement: The looptab screen calls c3po looptab
`r2d2 looptab` SHALL be implemented in r2d2 and SHALL NOT be dispatched through the c3po screen package. It SHALL list the jobs `looptab now` prints. `j` and `k` SHALL move and SHALL wrap. Enter SHALL run the selected job once with `looptab now` and that row's index. `q` SHALL quit. `?` SHALL toggle the shortcut list, and the list and `r2d2 looptab help` SHALL NOT print shortcut text until then. `e` SHALL call the exported c3po `looptab.JobsFile`, SHALL open that file in vim, and after vim exits SHALL call `looptab.Install` and SHALL reload the job list. Enter and `e` hand the terminal to the job or to vim; the reload after them, and every other `looptab now` listing, SHALL run in the background with a 10 second timeout while the screen paints `loading` and keeps `j`, `k`, `?`, and `q` working. Enter during a reload SHALL NOT run a job and SHALL say `still loading`. The cursor SHALL stay on the same job across a reload. With no registered file, c3po SHALL create `~/.config/c3po/looptab/jobs` from its template and register it as `jobs`. When vim is not on `PATH`, the screen SHALL say `vim is not on PATH`, SHALL stay up, and SHALL NOT install. The screen SHALL NOT shell out to `c3po`, SHALL NOT write the Looptab scheduler file or name its path, and SHALL NOT create a config directory under `~/.config/r2d2`. `r2d2 looptab --resume <id>` SHALL restore the selected job through the c3po screen session. The selected job SHALL be written to the session in the background, only when it changes, and leaving SHALL wait at most 2 seconds for that write. `r2d2 looptab help` SHALL name running a job and editing the jobs file. The menu line for looptab SHALL name both.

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
