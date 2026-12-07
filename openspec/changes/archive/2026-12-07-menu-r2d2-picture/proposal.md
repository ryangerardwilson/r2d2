## Why

The menu draws a small original R2-D2. The figure the operator asked for is a different picture: a taller droid whose feet are drawn with letters.

## What Changes

- The menu draws that R2-D2 picture. It is 24 lines, and its longest line is 32 runes. The photoreceptor is the O, and it still blinks. The letters I, J, L, and O stay, because they are the feet and the eye.
- The draw, one line every 70 ms from the top, the gray body, the white dome, the version block, and the keys stay as they are.
- The site footer that was printed under the picture is not part of the menu.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `r2d2`: the requirement "r2d2 opens the screens" names this picture instead of the 16-line figure with no letters.

## Impact

- `internal/menu/droid.go` and `internal/menu/droid_test.go`
- The living menu requirement, when this change is archived

## Non-goals

- No change to the version block, the hardware line, or the keys.
- No change to the web loading mark.
- The picture's source footer is not drawn.
