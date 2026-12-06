## Why

The r2d2 screen menu opens as a bare list under a plain `r2d2` title. It says nothing about the machine or the tools under it, so the operator runs four version commands and reads the pacman log to learn what is installed and when Omarchy last changed. The menu also has no mark of its own.

## What Changes

- Above the screen list, the menu draws an original ASCII R2-D2: a domed head, one round photoreceptor, a barrel body with panel lines, and three feet. It loads in one line every 70 ms from the top down, then only the photoreceptor blinks every 420 ms.
- The droid is painted in black, white, and gray only, with the web comet's sequences. The screen rows stay plain text.
- The droid is centered in the terminal width, and lines drop from its bottom when the terminal is too short for the droid, the versions, and the list.
- Under the droid, a dim block shows the r2d2, c3po, nebula, tesseract, and omarchy versions, the date and version of the last Omarchy package change, and one hardware line. r2d2's version is in process; the rest are read once in the background with a 2 second timeout per command.
- Keys, screen order, the shortcut toggle, and how Enter, `l`, `h`, `q`, and a returning screen behave do not change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `r2d2`: "r2d2 opens the screens" adds the droid, its paint and timing, and the version and hardware block. "The menu wraps" names `skills`, the last screen, where it named `rec`.

## Impact

- Code: `internal/menu/menu.go`, new `internal/menu/droid.go` and `internal/menu/facts.go`
- Tests: new `internal/menu/droid_test.go` and `internal/menu/facts_test.go`; the existing menu tests are unchanged
- Spec: `openspec/specs/r2d2/spec.md` when this change is archived
- The menu runs `c3po version`, `nebula version`, `tesseract version`, and `omarchy-version` once per open, off the key loop, and reads `/var/log/pacman.log`, `/sys/devices/virtual/dmi/id/sys_vendor`, `product_name`, `/proc/cpuinfo`, and `/proc/meminfo`.

## Non-goals

- No color other than black, white, and gray, and no lipgloss.
- No change to the screens, their order, or the keys.
- No machine id, serial number, token, or key on screen.
- No refresh of the facts while the menu is open.
- No change to the `screens-paint-first-and-read-keep` change.
