## Why

The menu paints the R2-D2 body in gray and blinks the eye back to that gray. The figure should be one white.

## What Changes

- Every line of the figure uses the same bright white, `\x1b[1;97m`.
- When the figure is whole, the tick stops. The eye does not blink.
- The version block under the figure stays dim.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `r2d2`: the menu figure is one white, and the tick stops when it is whole.

## Impact

`internal/menu/droid.go`, `internal/menu/menu.go`, and `internal/menu/droid_test.go`.

## Non-goals

- The version and hardware lines stay dim.
- The draw from the top stays.
