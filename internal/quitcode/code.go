// Package quitcode is the status a screen uses when q quits r2d2.
// The screen menu starts each screen with FromMenu set. h exits 0 and the
// menu stays. q exits App and the menu quits. A screen opened on its own
// exits 0 for both, because that process is r2d2.
package quitcode

import (
	"errors"
	"os"
	"os/exec"
)

// App is the exit status of q when the screen menu is the parent.
// 1 is a failed screen and 2 is a usage error, so App is neither.
const App = 86

// FromMenu is the environment variable the screen menu sets on a screen.
const FromMenu = "R2D2_FROM_MENU"

// Process maps a screen's chosen status onto the process status.
func Process(code int) int {
	if code == App && os.Getenv(FromMenu) != "1" {
		return 0
	}
	return code
}

// AppExit reports whether err is a process that exited with App.
func AppExit(err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == App
}
