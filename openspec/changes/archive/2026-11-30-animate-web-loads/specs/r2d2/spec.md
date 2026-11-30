## MODIFIED Requirements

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
