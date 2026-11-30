## MODIFIED Requirements

### Requirement: The admin screen uses the site API

`r2d2 web` SHALL call the ryangerardwilson.com admin API. The default origin SHALL be `https://ryangerardwilson.com`. `R2D2_WEB_ORIGIN` SHALL override it. The admin API key SHALL be read with nebula `crypt` from vault Root, item `RGW_API_KEY`, unless `R2D2_WEB_TOKEN` is set. The key SHALL NOT be printed, including in an error. A non-terminal SHALL print the web help and SHALL exit 0. `r2d2 web help` SHALL exit 0 and SHALL name `:Wrap` and `RGW_API_KEY`. Extra arguments SHALL exit 2.

The screen SHALL list, create, edit, and delete essays, edit the landing page, list, create, edit, and delete pages, and list, create, and revoke API keys. It SHALL move a future essay up or down in the queue and SHALL edit the weekly publish slot. It SHALL set the portrait and the cover from a file path. It SHALL refuse to delete the pages `about`, `privacy`, and `fulfillment`.

Saving an essay, a page, or a landing field SHALL write the text the operator saved. The screen SHALL NOT call `grok` and SHALL NOT call `POST /api/v1/proof`.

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

