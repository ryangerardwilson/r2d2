## Context

The screen menu starts each screen with `tea.ExecProcess`. The child exits 0 today for `q`, and the menu stays. Web uses `q` as back on a section and as quit on its own menu. Flat screens use `q` to leave, which returns to the menu.

## Goals / Non-Goals

**Goals:**

- `h` goes back one level. `l` does what Enter does. `q` quits r2d2.
- A failed screen still returns to the menu with its status.

**Non-Goals:**

- Keys inside a typed field. `h`, `l`, and `q` stay characters there.
- c3po screen package keys.

## Decisions

- `h` on a screen root exits 0. The menu stays.
- `q` sets exit status 86 (`quitcode.App`). The menu quits only for that status. Status 1 and 2 still mean a failed screen and a usage error.
- The menu sets `R2D2_FROM_MENU=1` on the child. A screen opened on its own maps 86 back to 0, because that process is r2d2. Inside web, `h` on a section still returns to the web menu, and `q` still ends the process.
- `ctrl+c` still leaves the current screen.
- Web still waits for writes on `q`. A second `q` quits at once. `h` during that wait does not cancel the quit.

## Risks / Trade-offs

- A child that exits 86 for some other reason closes the menu. r2d2's own screens are the only ones that use that status.
