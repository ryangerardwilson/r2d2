package screen

import (
	"bytes"
	"testing"
)

func TestLaunchPassesTheScreenArguments(t *testing.T) {
	var out, errb bytes.Buffer
	code := Launch("o", []string{"help"}, &out, &errb)
	text := out.String() + errb.String()
	if code != 0 || !bytes.Contains([]byte(text), []byte("r2d2 o")) {
		t.Fatalf("code %d\n%s", code, text)
	}
	code = Launch("nlp", nil, &out, &errb)
	if code != 2 {
		t.Fatalf("nlp %d", code)
	}
	out.Reset()
	errb.Reset()
	code = Launch("slack", []string{"help"}, &out, &errb)
	text = out.String() + errb.String()
	if code != 0 || !bytes.Contains([]byte(text), []byte("r2d2 slack")) || !bytes.Contains([]byte(text), []byte("Opening an item does not mark it read")) || !bytes.Contains([]byte(text), []byte("syncs the desk from Slack")) {
		t.Fatalf("slack %d\n%s", code, text)
	}
}

func TestWebIsAScreenAndNlpIsNot(t *testing.T) {
	if !Known("web") || !Known("looptab") || !Known("slack") || !Known("health") || !Known("rec") || Known("nlp") {
		t.Fatal("screen list")
	}
}

func TestMusicaIsNotAScreen(t *testing.T) {
	if Known("musica") || Own("musica") {
		t.Fatal("musica is a screen")
	}
}

func TestHealthAndMusicaAreNotSentToC3po(t *testing.T) {
	for _, name := range []string{"web", "looptab", "health", "musica", "rec"} {
		var out, errb bytes.Buffer
		if code := Launch(name, []string{"help"}, &out, &errb); code != 2 || !bytes.Contains(errb.Bytes(), []byte("unknown screen")) {
			t.Fatalf("%s %d\n%s", name, code, out.String()+errb.String())
		}
	}
}

func TestTheMenuListsDocsAfterO(t *testing.T) {
	if !Known("docs") || !Own("docs") {
		t.Fatal("docs is not an r2d2 screen")
	}
	for i, s := range Screens {
		if s.Name == "o" && (i+1 >= len(Screens) || Screens[i+1].Name != "docs") {
			t.Fatalf("docs is not after o: %v", Screens)
		}
	}
	var out, errb bytes.Buffer
	if code := Launch("docs", []string{"help"}, &out, &errb); code != 2 {
		t.Fatalf("docs was sent to c3po: %d", code)
	}
}

func TestSkillsIsAScreenRunInsideR2d2(t *testing.T) {
	if !Known("skills") || !Own("skills") {
		t.Fatal("skills is not an r2d2 screen")
	}
	var out, errb bytes.Buffer
	if code := Launch("skills", []string{"help"}, &out, &errb); code != 2 {
		t.Fatalf("skills was sent to c3po: %d", code)
	}
}
