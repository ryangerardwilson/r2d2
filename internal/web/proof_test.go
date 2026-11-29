package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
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
