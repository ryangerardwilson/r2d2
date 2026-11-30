package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

var (
	colorSGR = regexp.MustCompile(`\x1b\[(3[1-6]|9[1-6])`)
	anySGR   = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

// working is a screen with one job on the wire.
func working(s screen, in intent) model {
	return model{origin: "https://example.test", screen: s, width: 80, height: 24, running: true, work: []job{{id: 1, intent: in}}}
}

func ticked(m model) (model, tea.Cmd) {
	next, cmd := m.Update(tickMsg{})
	return next.(model), cmd
}

func TestTheCometTravelsAndWraps(t *testing.T) {
	seen := map[string]bool{}
	for frame := 0; frame < cometTrack; frame++ {
		mark := comet(frame)
		if seen[mark] {
			t.Fatalf("frame %d repeats an earlier frame: %q", frame, mark)
		}
		seen[mark] = true
		if anySGR.ReplaceAllString(mark, "") != strings.Repeat("·", cometTrack) || colorSGR.MatchString(mark) {
			t.Fatalf("frame %d is not the track: %q", frame, mark)
		}
		bright := 0
		for i := 0; i < cometTrack; i++ {
			if cometLit(i, frame) {
				bright++
			}
		}
		if bright != cometLen || !strings.Contains(mark, styleActive) || !strings.Contains(mark, styleMuted) {
			t.Fatalf("frame %d has %d bright dots: %q", frame, bright, mark)
		}
	}
	if comet(cometTrack) != comet(0) {
		t.Fatal("the comet did not wrap")
	}
}

func TestALoadPaintsAMovingCometInGrayAndWhite(t *testing.T) {
	m := working(scrEssays, loadEssays{})
	first := m.View()
	if !strings.HasPrefix(m.workLine(), "loading") || !strings.Contains(first, "loading") {
		t.Fatalf("the first frame does not say loading\n%q", first)
	}
	m, cmd := ticked(m)
	one := m.View()
	m, again := ticked(m)
	two := m.View()
	if cmd == nil || again == nil || !m.ticking {
		t.Fatal("the tick stopped while the load was queued")
	}
	if _, ok := cmd().(tickMsg); !ok {
		t.Fatal("the tick did not ask for the next tick")
	}
	if first == one || one == two {
		t.Fatalf("a tick did not move the comet\n%q\n%q\n%q", first, one, two)
	}
	for _, view := range []string{first, one, two} {
		if colorSGR.MatchString(view) || strings.Contains(view, "no essays") || !strings.Contains(view, "loading") {
			t.Fatalf("view %q", view)
		}
		if !strings.Contains(view, styleMuted) || !strings.Contains(view, styleActive) {
			t.Fatalf("no comet in %q", view)
		}
	}
}

func TestAnEmptyEssayListSaysSoAndTheCometStops(t *testing.T) {
	f := newFakeSite(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/posts":
			_, _ = w.Write([]byte(`[]`))
		case "/api/v1/schedule":
			_ = json.NewEncoder(w).Encode(Schedule{Weekday: 6, Time: "04:00", Zone: "Asia/Kolkata"})
		default:
			http.NotFound(w, r)
		}
	})
	m := model{origin: f.srv.URL, client: &Client{Origin: f.srv.URL, Token: "rgw_test"}, screen: scrMenu, width: 80, height: 24}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 || !m.ticking {
		t.Fatalf("the load did not start beside one tick: %v ticking %v", batch, m.ticking)
	}
	if view := m.View(); strings.Contains(view, "no essays") || !strings.Contains(view, styleActive) {
		t.Fatalf("an unloaded list\n%q", view)
	}
	next, cmd = m.Update(batch[0]())
	m = next.(model)
	if cmd != nil || m.site.posts == nil || len(m.site.posts) != 0 || len(m.work) != 0 {
		t.Fatalf("the empty answer was not taken: posts %v work %v status %q", m.site.posts, m.work, m.status)
	}
	m, cmd = ticked(m)
	if cmd != nil || m.ticking {
		t.Fatal("an idle screen kept ticking")
	}
	if view := m.View(); !strings.Contains(view, "no essays") || strings.Contains(view, "\x1b[") {
		t.Fatalf("an empty list\n%q", view)
	}
	// a refresh of a list that has arrived keeps the list and animates the work line only
	m, _ = press(t, m, "h")
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)
	if view := m.View(); !strings.Contains(view, "no essays") || !strings.Contains(m.workLine(), styleActive) {
		t.Fatalf("a refresh\n%q", view)
	}
}

func TestAWriteLineStaysPlainAndDoesNotTick(t *testing.T) {
	writes := []intent{saveEssay{title: "A", body: "B"}, savePage{slug: "now"}, editField{key: "hero"}, moveEssay{slug: "a", way: "up"},
		dropEssay{slug: "a"}, dropPage{slug: "now"}, newKey{name: "n"}, dropKey{id: 1}, setPhoto{name: "portrait"}, editSchedule{field: "time"}}
	for _, in := range writes {
		m := working(scrMenu, in)
		if view := m.View(); strings.Contains(view, "\x1b[") || !strings.Contains(view, in.label()) {
			t.Fatalf("%T line %q", in, view)
		}
		moved, cmd := press(t, m, "j")
		if cmd != nil || moved.ticking || moved.cursor != 1 {
			t.Fatalf("%T started a tick: cursor %d", in, moved.cursor)
		}
		if _, cmd := ticked(m); cmd != nil {
			t.Fatalf("%T kept a tick going", in)
		}
	}
	save := working(scrEssays, saveEssay{title: "A", body: "B"})
	if view := save.View(); strings.Contains(view, "\x1b[") || !strings.Contains(view, "saving") {
		t.Fatalf("save line %q", view)
	}
}

func TestKeysMoveWhileALoadIsQueuedAndOneTickRuns(t *testing.T) {
	m := working(scrPages, loadPages{})
	m.site.pages = []Page{{Slug: "about", Title: "About"}, {Slug: "now", Title: "Now"}, {Slug: "uses", Title: "Uses"}}
	m, first := press(t, m, "j")
	if m.cursor != 1 || first == nil || !m.ticking {
		t.Fatalf("j while loading: cursor %d ticking %v", m.cursor, m.ticking)
	}
	m, second := press(t, m, "j")
	if m.cursor != 2 || second != nil {
		t.Fatalf("a second key started a second tick: cursor %d", m.cursor)
	}
	view := m.View()
	if !strings.Contains(markedLine(view), "uses") || !strings.Contains(view, "about") || strings.Contains(view, "no pages") {
		t.Fatalf("the list left the screen during the refresh\n%q", view)
	}
	if strings.Count(view, styleActive) != 1 || !strings.HasPrefix(m.workLine(), "loading  ") {
		t.Fatalf("the comet is not on the work line alone\n%q", view)
	}
	help, _ := press(t, m, "?")
	if shown := help.View(); strings.Contains(shown, "\x1b[") || !strings.Contains(shown, "h      back") {
		t.Fatalf("help\n%q", shown)
	}
	if back, _ := press(t, m, "h"); back.screen != scrMenu {
		t.Fatalf("h went to %v", back.screen)
	}
}

func TestAListShowsTheCometOnlyUntilItArrives(t *testing.T) {
	lists := []struct {
		screen  screen
		load    intent
		word    string
		arrived site
	}{
		{scrEssays, loadEssays{}, "no essays", site{posts: []Post{}}},
		{scrPages, loadPages{}, "no pages", site{pages: []Page{}}},
		{scrKeys, loadKeys{}, "no keys", site{keys: []Key{}}},
	}
	for _, list := range lists {
		waiting := working(list.screen, list.load)
		if view := waiting.View(); strings.Contains(view, list.word) || strings.Count(view, styleActive) != 2 {
			t.Fatalf("waiting on %s\n%q", list.word, view)
		}
		behind := working(list.screen, readKey{})
		behind.work = append(behind.work, job{id: 2, intent: list.load})
		if view := behind.View(); strings.Contains(view, list.word) || !strings.Contains(view, "reading the API key, 1 more") {
			t.Fatalf("waiting behind the key on %s\n%q", list.word, view)
		}
		refresh := working(list.screen, list.load)
		refresh.site = list.arrived
		if view := refresh.View(); !strings.Contains(view, "  "+list.word+"\n") || strings.Count(view, styleActive) != 1 {
			t.Fatalf("an arrived empty list on %s\n%q", list.word, view)
		}
		idle := model{screen: list.screen, width: 80, height: 24}
		if view := idle.View(); !strings.Contains(view, "  "+list.word+"\n") || strings.Contains(view, "\x1b[") {
			t.Fatalf("an idle %s\n%q", list.word, view)
		}
	}
}

func TestTheLandingRowsWaitWithTheCometAndStayOnceArrived(t *testing.T) {
	idle := model{screen: scrLanding, width: 80, height: 24}
	if view := idle.View(); !strings.Contains(view, "  loading\n") || strings.Contains(view, "\x1b[") {
		t.Fatalf("an idle landing screen\n%q", view)
	}
	m := working(scrLanding, loadLanding{})
	if view := m.View(); strings.Contains(view, "  loading\n") || strings.Count(view, styleActive) != 2 {
		t.Fatalf("a landing page on the way\n%q", view)
	}
	m.site.landing = &Landing{Hero: "I write essays here."}
	view := m.View()
	if !strings.Contains(view, "I write essays here.") || strings.Count(view, styleActive) != 1 || !strings.HasPrefix(m.workLine(), "loading  ") {
		t.Fatalf("a reload dropped the rows\n%q", view)
	}
}

func TestAReloadAfterAFailedWriteStartsTheTick(t *testing.T) {
	m := working(scrEssays, moveEssay{slug: "b", way: "up"})
	m.site.posts, m.lastID = queue(), 1
	next, cmd := m.Update(doneMsg{id: 1, err: errors.New("could not reach the site")})
	m = next.(model)
	if _, ok := m.work[0].intent.(loadEssays); !ok || !m.ticking || cmd == nil {
		t.Fatalf("the reload did not start with a tick: %v ticking %v", m.work, m.ticking)
	}
	if batch, ok := cmd().(tea.BatchMsg); !ok || len(batch) != 2 {
		t.Fatal("the reload did not start beside one tick")
	}
	if titles(m.essays()) != "A B C Z" || !strings.Contains(m.workLine(), styleActive) {
		t.Fatalf("the list left the screen during the reload\n%q", m.View())
	}
}
