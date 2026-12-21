## ADDED Requirements

### Requirement: r2d2 l337 browses and edits shared cross-agent memory

`r2d2` SHALL include `l337` in its screen menu and CLI dispatch, calling `github.com/ryangerardwilson/l337/memory` in process. Without a terminal or with `help`, `r2d2 l337` SHALL print its help and exit 0.

#### Scenario: r2d2 l337 help prints screen usage

- **GIVEN** `r2d2 l337 help` is invoked without a terminal
- **WHEN** `cli.Run` dispatches `l337`
- **THEN** it MUST exit 0 and describe `r2d2 l337`
