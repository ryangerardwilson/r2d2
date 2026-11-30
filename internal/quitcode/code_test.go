package quitcode

import (
	"os/exec"
	"testing"
)

func TestProcessStaysZeroOffTheMenu(t *testing.T) {
	t.Setenv(FromMenu, "")
	if Process(App) != 0 || Process(0) != 0 || Process(2) != 2 {
		t.Fatalf("off menu %d %d %d", Process(App), Process(0), Process(2))
	}
	t.Setenv(FromMenu, "1")
	if Process(App) != App || Process(0) != 0 {
		t.Fatalf("on menu %d %d", Process(App), Process(0))
	}
}

func TestAppExitMatchesTheStatus(t *testing.T) {
	cmd := exec.Command("sh", "-c", "exit 86")
	err := cmd.Run()
	if !AppExit(err) {
		t.Fatal(err)
	}
	other := exec.Command("sh", "-c", "exit 1")
	if AppExit(other.Run()) || AppExit(nil) {
		t.Fatal("a different status looked like quit")
	}
}
