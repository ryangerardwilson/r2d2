## MODIFIED Requirements

### Requirement: The health screen keys and output

`j` and `k` SHALL move and SHALL wrap. `g` and `G` SHALL jump to the first and the last row. `r` SHALL check again. `h` SHALL leave the screen. `q` SHALL quit r2d2. `?` SHALL show the shortcut list, and a second `?` SHALL hide it. The screen SHALL NOT write shortcut text until `?`. While the list is open, `j` and `k` SHALL NOT move. The screen SHALL paint in black, white, and gray only: `down` SHALL be bold, `waiting` SHALL be dim, and `ok` SHALL be plain. When stdout is not a terminal, `r2d2 health` SHALL print the rows and SHALL exit 0 without opening the TUI. `r2d2 health help` SHALL explain the screen and SHALL exit 0.

#### Scenario: A pipe prints rows

- **WHEN** the operator runs `r2d2 health` with stdout on a pipe
- **THEN** each row SHALL be printed with its state and reason
- **AND** the command SHALL exit 0

#### Scenario: Shortcuts wait for question mark

- **WHEN** the screen opens
- **THEN** the view SHALL NOT contain shortcut text
- **AND** `?` SHALL show the list, which names `r` as reload
- **AND** `j` SHALL NOT move while the list is open
