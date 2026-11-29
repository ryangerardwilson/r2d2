package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func stubProof(t *testing.T, fn proofFunc) {
	t.Helper()
	prev := proofRun
	proofRun = fn
	t.Cleanup(func() { proofRun = prev })
}

func pairOut(title, body string) string {
	raw, err := json.Marshal(map[string]any{"structuredOutput": proofPair{Title: title, Body: body}})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func fieldOut(text string) string {
	raw, err := json.Marshal(map[string]any{"structuredOutput": proofText{Text: text}})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func TestProofPayloadReadsTheCorrection(t *testing.T) {
	cases := []string{
		`{"structuredOutput":{"title":"A title","body":"This is the body."}}`,
		`{"text":"{\"title\":\"A title\",\"body\":\"This is the body.\"}","structuredOutput":null}`,
		`{"title":"A title","body":"This is the body."}`,
		"```json\n{\"title\":\"A title\",\"body\":\"This is the body.\"}\n```",
	}
	for _, stdout := range cases {
		var pair proofPair
		if err := decodeProof(stdout, &pair); err != nil || pair.Title != "A title" || pair.Body != "This is the body." {
			t.Fatalf("%s -> %+v %v", stdout, pair, err)
		}
	}
	if _, err := proofPayload("  "); !errors.Is(err, errProof) {
		t.Fatal(err)
	}
}

func TestProofPairKeepsACorrectionAndRejectsAnEmptyOrInventedField(t *testing.T) {
	stubProof(t, func(system, user, schema string) (string, error) {
		if !strings.Contains(system, "Leave a clear sentence alone") || !strings.Contains(system, "Do not rewrite") {
			t.Fatalf("system %s", system)
		}
		if !strings.Contains(user, "A titel") || schema != proofPairSchema {
			t.Fatalf("user %s schema %s", user, schema)
		}
		return pairOut("A title", "This is the body."), nil
	})
	title, body, err := proofPairText("A titel", "This is teh body.")
	if err != nil || title != "A title" || body != "This is the body." {
		t.Fatalf("%q %q %v", title, body, err)
	}
	proofRun = func(string, string, string) (string, error) {
		return pairOut("  ", "This is the body."), nil
	}
	if _, _, err := proofPairText("A titel", "This is teh body."); !errors.Is(err, errProof) {
		t.Fatal(err)
	}
	proofRun = func(string, string, string) (string, error) {
		return pairOut("A title", "Invented."), nil
	}
	if _, _, err := proofPairText("A titel", ""); !errors.Is(err, errProof) {
		t.Fatal(err)
	}
	proofRun = func(string, string, string) (string, error) {
		t.Fatal("grok ran")
		return "", nil
	}
	title, body, err = proofPairText("  ", "")
	if err != nil || title != "  " || body != "" {
		t.Fatalf("%q %q %v", title, body, err)
	}
}

func TestProofFieldSkipsLinksEmptyTextAndPhotos(t *testing.T) {
	ran := false
	stubProof(t, func(system, user, schema string) (string, error) {
		ran = true
		if !strings.Contains(system, "text is the field") || schema != proofTextSchema || !strings.Contains(user, "tehn") {
			t.Fatalf("system %s user %s schema %s", system, user, schema)
		}
		return fieldOut("I write essays here, now and then."), nil
	})
	got, err := proofField("hero", "I write essays here, now and tehn.")
	if err != nil || got != "I write essays here, now and then." || !ran {
		t.Fatalf("%q %v ran %v", got, err, ran)
	}
	ran = false
	for _, key := range []string{"resource.href", "social.0.url", "portrait", "cover"} {
		got, err = proofField(key, "https://ryangerardwilson.com")
		if err != nil || got != "https://ryangerardwilson.com" || ran {
			t.Fatalf("%s %q %v", key, got, err)
		}
	}
	got, err = proofField("hero", "  ")
	if err != nil || got != "  " || ran {
		t.Fatalf("empty %q %v", got, err)
	}
}

func TestSaveEssayPostsTheCorrectionAndSkipsTheProofRoute(t *testing.T) {
	stubProof(t, func(string, string, string) (string, error) {
		return pairOut("A title", "This is the body."), nil
	})
	var got map[string]string
	f := newFakeSite(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/proof" {
			t.Fatal("proof route")
		}
		raw, _ := io.ReadAll(r.Body)
		if json.Unmarshal(raw, &got) != nil {
			t.Fatalf("body %s", raw)
		}
		writeQueue(w, []Post{{Slug: "a-title", Title: got["title"], Body: got["body"], PublishedAt: days(1)}})
	})
	client := &Client{Origin: f.srv.URL, Token: "t"}
	ans, err := (saveEssay{title: "A titel", body: "This is teh body."}).send(client, site{})
	if err != nil || got["title"] != "A title" || got["body"] != "This is the body." || ans.status != "saved" {
		t.Fatalf("%+v %v %v", got, ans, err)
	}
	if seen := f.seen(); len(seen) != 1 || seen[0] != "POST /api/v1/posts" {
		t.Fatal(seen)
	}
	_, err = (saveEssay{slug: "a-title", title: "A titel", body: "This is teh body."}).send(client, site{})
	if err != nil {
		t.Fatal(err)
	}
	if seen := f.seen(); len(seen) != 2 || seen[1] != "PUT /api/v1/posts/a-title" {
		t.Fatal(seen)
	}
}

func TestAFailedProofreadDoesNotWrite(t *testing.T) {
	stubProof(t, func(string, string, string) (string, error) {
		return "", errProof
	})
	f := newFakeSite(t, func(http.ResponseWriter, *http.Request) {
		t.Fatal("the site was written")
	})
	client := &Client{Origin: f.srv.URL, Token: "t"}
	for _, send := range []func() error{
		func() error {
			_, err := (saveEssay{title: "A titel", body: "teh"}).send(client, site{})
			return err
		},
		func() error {
			_, err := (savePage{slug: "about", title: "A titel", body: "teh"}).send(client, site{})
			return err
		},
		func() error {
			_, err := (editField{key: "hero", value: "tehn"}).send(client, site{})
			return err
		},
	} {
		if err := send(); !errors.Is(err, errProof) {
			t.Fatal(err)
		}
	}
	if len(f.seen()) != 0 {
		t.Fatal(f.seen())
	}
	if !answered(errProof) || !answered(errNoGrok) {
		t.Fatal("a failed proofread would reload")
	}
}

func TestSavePageAndLandingPostTheCorrection(t *testing.T) {
	stubProof(t, func(_, user, schema string) (string, error) {
		if schema == proofTextSchema {
			return fieldOut("I write essays here, now and then."), nil
		}
		if !strings.Contains(user, "A titel") {
			t.Fatal(user)
		}
		return pairOut("A title", "The body."), nil
	})
	f := newFakeSite(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/api/v1/pages/about":
			var page Page
			if json.Unmarshal(raw, &page) != nil || page.Title != "A title" || page.Body != "The body." {
				t.Fatalf("page %s", raw)
			}
			_ = json.NewEncoder(w).Encode(PageAnswer{Page: page, Pages: []Page{page}})
		case "/api/v1/landing":
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`{"hero":"old"}`))
				return
			}
			var landing Landing
			if json.Unmarshal(raw, &landing) != nil || landing.Hero != "I write essays here, now and then." {
				t.Fatalf("landing %s", raw)
			}
			_ = json.NewEncoder(w).Encode(landing)
		default:
			t.Fatalf("path %s", r.URL.Path)
		}
	})
	client := &Client{Origin: f.srv.URL, Token: "t"}
	if _, err := (savePage{slug: "about", title: "A titel", body: "The body."}).send(client, site{}); err != nil {
		t.Fatal(err)
	}
	ans, err := (editField{key: "hero", value: "I write essays here, now and tehn."}).send(client, site{})
	if err != nil || ans.landing == nil || ans.landing.Hero != "I write essays here, now and then." {
		t.Fatalf("%+v %v", ans.landing, err)
	}
}

func TestLinksScheduleAndEmptyFieldsDoNotRunGrok(t *testing.T) {
	stubProof(t, func(string, string, string) (string, error) {
		t.Fatal("grok ran")
		return "", nil
	})
	landingPuts := 0
	f := newFakeSite(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		switch {
		case r.URL.Path == "/api/v1/landing" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{}`))
		case r.URL.Path == "/api/v1/landing":
			landingPuts++
			var landing Landing
			if json.Unmarshal(raw, &landing) != nil {
				t.Fatalf("landing %s", raw)
			}
			if landingPuts == 1 && landing.Resource.Href != "https://example.com/a" {
				t.Fatalf("link %s", raw)
			}
			if landingPuts == 2 && landing.Hero != "" {
				t.Fatalf("cleared hero %s", raw)
			}
			_ = json.NewEncoder(w).Encode(landing)
		case r.URL.Path == "/api/v1/schedule" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"weekday":6,"time":"04:00","zone":"Asia/Kolkata"}`))
		case r.URL.Path == "/api/v1/schedule":
			_, _ = w.Write([]byte(`{"weekday":6,"time":"05:00","zone":"Asia/Kolkata","posts":[]}`))
		default:
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
	})
	client := &Client{Origin: f.srv.URL, Token: "t"}
	if _, err := (editField{key: "resource.href", value: "https://example.com/a"}).send(client, site{}); err != nil {
		t.Fatal(err)
	}
	if _, err := (editField{key: "hero", value: ""}).send(client, site{}); err != nil {
		t.Fatal(err)
	}
	if _, err := (editSchedule{field: "time", value: "05:00"}).send(client, site{}); err != nil {
		t.Fatal(err)
	}
}

func TestTextSavesSayProofreading(t *testing.T) {
	if (saveEssay{}).label() != "proofreading" || (savePage{}).label() != "proofreading" {
		t.Fatal("essay or page")
	}
	if (editField{key: "hero", value: "Hi"}).label() != "proofreading" {
		t.Fatal("hero")
	}
	if (editField{key: "resource.href", value: "https://a"}).label() != "saving" || (editField{key: "hero", value: "  "}).label() != "saving" {
		t.Fatal("skip")
	}
}

func TestGrokArgsStayHeadless(t *testing.T) {
	args := strings.Join(grokArgs("/tmp/r2d2-proof", "/tmp/r2d2-proof/prompt.txt", "/tmp/r2d2-proof/system.txt", proofPairSchema), "\n")
	for _, want := range []string{
		"--cwd\n/tmp/r2d2-proof",
		"--prompt-file\n/tmp/r2d2-proof/prompt.txt",
		"--json-schema\n" + proofPairSchema,
		"--output-format\njson",
		"--max-turns\n1",
		"--no-subagents",
		"--disable-web-search",
		"--no-memory",
		"--model\n" + proofModel,
		"--reasoning-effort\nlow",
		"--verbatim",
	} {
		if !strings.Contains(args, want) {
			t.Fatalf("missing %q\n%s", want, args)
		}
	}
	for _, field := range strings.Split(args, "\n") {
		if field == "-p" || field == "--single" || strings.Contains(field, "api.x.ai") || strings.Contains(field, "XAI_API_KEY") {
			t.Fatal(field)
		}
	}
}

func TestRunGrokReportsAMissingCommand(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := runGrok(proofSystemPair, `{"title":"A","body":"B"}`, proofPairSchema)
	if !errors.Is(err, errNoGrok) {
		t.Fatal(err)
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			i += 2
			for i < len(s) && s[i] != 'm' {
				i++
			}
			if i < len(s) {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func sgrCodes(s string) []string {
	var codes []string
	for i := 0; i < len(s); {
		if s[i] != 0x1b || i+1 >= len(s) || s[i+1] != '[' {
			i++
			continue
		}
		j := i + 2
		for j < len(s) && s[j] != 'm' {
			j++
		}
		if j >= len(s) {
			break
		}
		codes = append(codes, s[i+2:j])
		i = j + 1
	}
	return codes
}

func proofSGR(t *testing.T, s string) {
	t.Helper()
	allowed := map[string]bool{"0": true, "1": true, "1;97": true, "90": true, "7": true}
	for _, code := range sgrCodes(s) {
		if !allowed[code] {
			t.Fatalf("sgr %q", code)
		}
	}
}

func TestProofGlowStaysMonochrome(t *testing.T) {
	first, second := proofGlow(0), proofGlow(1)
	if first == second {
		t.Fatal("frames match")
	}
	if strings.Count(first, "\x1b[7m") != 1 || strings.Count(second, "\x1b[7m") != 1 {
		t.Fatal("mark")
	}
	for frame := 0; frame < 40; frame++ {
		line := proofGlow(frame)
		plain := stripANSI(line)
		if strings.Contains(plain, "\x1b") || !strings.Contains(plain, "proofreading") || strings.Count(line, "\x1b[7m") != 1 {
			t.Fatalf("frame %d: %q", frame, plain)
		}
		proofSGR(t, line)
	}
	if !strings.Contains(first, "\x1b[1;97m") || !strings.Contains(first, "\x1b[90m") {
		t.Fatal("shade")
	}
}

func TestProofLineMovesWhileGrokRuns(t *testing.T) {
	m := model{
		origin:  "https://ryangerardwilson.com",
		width:   80,
		height:  24,
		running: true,
		pulseID: 1,
		work:    []job{{id: 1, intent: saveEssay{title: "A titel", body: "Body."}}},
	}
	first := m.View()
	if !strings.Contains(first, "\x1b[1;97m") || !strings.Contains(stripANSI(first), "proofreading") {
		t.Fatalf("first: %q", first)
	}
	next, cmd := m.Update(pulseMsg{id: 1})
	moved := next.(model)
	if cmd == nil || moved.pulse != 1 || moved.View() == first {
		t.Fatal("frame")
	}
	stale, cmd := moved.Update(pulseMsg{id: 0})
	if cmd != nil || stale.(model).pulse != 1 {
		t.Fatal("stale")
	}
	keyed, cmd := moved.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	km := keyed.(model)
	if cmd != nil || km.cursor != 1 || !strings.Contains(stripANSI(km.View()), "proofreading") {
		t.Fatal("key")
	}
	again, cmd := km.Update(pulseMsg{id: km.pulseID})
	if cmd == nil || again.(model).pulse != km.pulse+1 {
		t.Fatal("tick died")
	}
	idle := km
	idle.running = false
	stopped, cmd := idle.Update(pulseMsg{id: idle.pulseID})
	if cmd != nil || stopped.(model).pulse != idle.pulse {
		t.Fatal("idle tick")
	}
}

func TestProofLineStopsWhenTheJobEnds(t *testing.T) {
	m := model{
		client:  &Client{Origin: "https://example.com", Token: "t"},
		width:   80,
		height:  24,
		running: true,
		pulseID: 4,
		pulse:   2,
		work:    []job{{id: 9, intent: saveEssay{title: "A", body: "B"}}},
	}
	next, cmd := m.finish(doneMsg{id: 9, err: errProof})
	got := next.(model)
	if cmd != nil || got.proofing() || got.pulseID == 4 {
		t.Fatalf("pulse %d cmd %v", got.pulseID, cmd != nil)
	}
	if strings.Contains(got.View(), "proofreading") || strings.Contains(got.View(), "\x1b[") {
		t.Fatalf("still moving: %q", got.View())
	}
	again, cmd := got.Update(pulseMsg{id: 4})
	if cmd != nil || again.(model).pulse != 2 {
		t.Fatal("old tick")
	}
}

func TestOtherWorkStaysPlain(t *testing.T) {
	saving := model{
		width: 80, height: 24, running: true,
		work: []job{{id: 1, intent: editSchedule{}}, {id: 2, intent: saveEssay{title: "A", body: "B"}}},
	}
	view := saving.View()
	if strings.Contains(view, "\x1b[") || !strings.Contains(view, "saving, 1 more") {
		t.Fatalf("saving: %q", view)
	}
	opened := newModel("https://ryangerardwilson.com", "", func() (string, error) { return "", nil })
	if opened.pulseID != 0 || strings.Contains(opened.View(), "\x1b[") || !strings.Contains(opened.View(), "reading the API key") {
		t.Fatalf("key: %q", opened.View())
	}
}

func TestEnqueueProofStartsTheMark(t *testing.T) {
	m := model{
		client: &Client{Origin: "https://ryangerardwilson.com", Token: "t"},
		origin: "https://ryangerardwilson.com",
		width:  80,
		height: 24,
	}
	cmd := m.enqueue(saveEssay{title: "Hi", body: "There."})
	if cmd == nil || m.pulseID == 0 || m.pulse != 0 || !m.proofing() {
		t.Fatal("start")
	}
	view := m.View()
	if !strings.Contains(view, "\x1b[1;97m") || !strings.Contains(stripANSI(view), "proofreading") {
		t.Fatalf("view: %q", view)
	}
	m.work = append(m.work, job{id: m.lastID + 1, intent: editSchedule{}})
	line := m.workLine()
	if !strings.HasSuffix(line, ", 1 more") || !strings.Contains(stripANSI(line), "proofreading") {
		t.Fatalf("queue: %q", line)
	}
}
