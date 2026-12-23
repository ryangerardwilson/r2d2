package docs

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// faultStore wraps store so tests can deterministically simulate losing and
// regaining connectivity to nebula without real SSH or network calls.
type faultStore struct {
	base     store
	mu       sync.Mutex
	offline  bool
	putErr   error
	putCalls int
}

var errOffline = errors.New("ssh: connect to host nebula: Connection refused")

func (f *faultStore) setOffline(v bool) {
	f.mu.Lock()
	f.offline = v
	f.mu.Unlock()
}

func (f *faultStore) puts() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.putCalls
}

func (f *faultStore) netErr() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.offline {
		return errOffline
	}
	return nil
}

func (f *faultStore) ensure(ctx context.Context) error {
	if err := f.netErr(); err != nil {
		return err
	}
	return f.base.ensure(ctx)
}

func (f *faultStore) list(ctx context.Context, prefix string) ([]entry, error) {
	if err := f.netErr(); err != nil {
		return nil, err
	}
	return f.base.list(ctx, prefix)
}

func (f *faultStore) create(ctx context.Context, prefix, name string) (string, error) {
	if err := f.netErr(); err != nil {
		return "", err
	}
	return f.base.create(ctx, prefix, name)
}

func (f *faultStore) mkdir(ctx context.Context, prefix, name string) (string, error) {
	if err := f.netErr(); err != nil {
		return "", err
	}
	return f.base.mkdir(ctx, prefix, name)
}

func (f *faultStore) remove(ctx context.Context, prefix string, row entry) error {
	if err := f.netErr(); err != nil {
		return err
	}
	return f.base.remove(ctx, prefix, row)
}

func (f *faultStore) rename(ctx context.Context, prefix string, row entry, name string) (string, error) {
	if err := f.netErr(); err != nil {
		return "", err
	}
	return f.base.rename(ctx, prefix, row, name)
}

func (f *faultStore) move(ctx context.Context, prefix string, row entry, dest string) (string, error) {
	if err := f.netErr(); err != nil {
		return "", err
	}
	return f.base.move(ctx, prefix, row, dest)
}

func (f *faultStore) get(ctx context.Context, key, local string) error {
	if err := f.netErr(); err != nil {
		return err
	}
	return f.base.get(ctx, key, local)
}

func (f *faultStore) put(ctx context.Context, local, key string) error {
	f.mu.Lock()
	f.putCalls++
	offline := f.offline
	putErr := f.putErr
	f.mu.Unlock()
	if offline {
		return errOffline
	}
	if putErr != nil {
		return putErr
	}
	return f.base.put(ctx, local, key)
}

func openWithFaults(t *testing.T) (*model, *faultStore, string) {
	t.Helper()
	t.Setenv("S3_ROOT", t.TempDir())
	t.Setenv("S3_SSH", "")
	xdg := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdg)
	fs := &faultStore{}
	m := newModel()
	m.store = fs
	m.editor = func(string) *exec.Cmd { t.Fatal("editor ran"); return nil }
	m.workbook = func(string) *exec.Cmd { t.Fatal("xl ran"); return nil }
	m.reload()
	m.settle()
	if m.failed != nil {
		t.Fatal(m.failed)
	}
	return m, fs, xdg
}

func TestUnchangedEditSkipsPut(t *testing.T) {
	m, fs, _ := openWithFaults(t)
	put(t, "notes.md", "same")
	m.reload()
	m.settle()
	m.editor = func(path string) *exec.Cmd {
		// Go offline while the editor is open, but exit without changing the file.
		fs.setOffline(true)
		return exec.Command("true")
	}
	press(m, "l")
	if fs.puts() != 0 {
		t.Fatalf("put called %d times for unchanged file", fs.puts())
	}
	if m.alarm || !strings.Contains(m.status, "no change") {
		t.Fatalf("alarm=%v status=%q", m.alarm, m.status)
	}
	if len(m.pending) != 0 {
		t.Fatalf("unexpected pending keys: %v", m.pending)
	}
}

func TestOfflineSavePersistsPendingMarksViewAndSyncsOnS(t *testing.T) {
	m, fs, xdg := openWithFaults(t)
	put(t, "taxes/plan.md", "v1")
	m.reload()
	m.settle()

	press(m, "l") // enter taxes/
	m.editor = func(path string) *exec.Cmd {
		fs.setOffline(true)
		return exec.Command("sh", "-c", `printf 'v2 offline edit' > "$1"`, "sh", path)
	}
	press(m, "l")

	// Remote still has v1; local outbox has v2 offline edit.
	if got := body(t, "taxes/plan.md"); got != "v1" {
		t.Fatalf("remote body = %q, want v1", got)
	}
	pendingPath := filepath.Join(xdg, "r2d2", "docs", "pending", "taxes", "plan.md")
	data, err := os.ReadFile(pendingPath)
	if err != nil {
		t.Fatalf("expected pending file at %s: %v", pendingPath, err)
	}
	if string(data) != "v2 offline edit" {
		t.Fatalf("pending body = %q", string(data))
	}
	if !m.alarm || !strings.Contains(m.status, "offline") || !strings.Contains(m.status, "s to retry") {
		t.Fatalf("alarm=%v status=%q", m.alarm, m.status)
	}
	if view := m.view(); !strings.Contains(view, "1 unsaved") || !strings.Contains(view, "plan.md  [unsaved]") {
		t.Fatalf("expected unsaved markers in view:\n%s", view)
	}

	// Navigating up while offline still shows taxes/ as unsaved.
	press(m, "h")
	if view := m.view(); !strings.Contains(view, "taxes/  [unsaved]") {
		t.Fatalf("expected ancestor dir unsaved marker:\n%s", view)
	}

	// Pressing s while still offline reports offline and preserves the pending file.
	press(m, "s")
	if !m.alarm || !strings.Contains(m.status, "offline") {
		t.Fatalf("offline sync status=%q alarm=%v", m.status, m.alarm)
	}
	if _, err := os.Stat(pendingPath); err != nil {
		t.Fatalf("pending file vanished while offline: %v", err)
	}

	// Reconnect and press s: uploads to nebula, removes pending file and empty dir.
	fs.setOffline(false)
	press(m, "s")
	if m.alarm || !strings.Contains(m.status, "synced /taxes/plan.md") {
		t.Fatalf("online sync alarm=%v status=%q", m.alarm, m.status)
	}
	if got := body(t, "taxes/plan.md"); got != "v2 offline edit" {
		t.Fatalf("remote body after sync = %q", got)
	}
	if _, err := os.Stat(pendingPath); !os.IsNotExist(err) {
		t.Fatalf("pending file stayed after sync: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(pendingPath)); !os.IsNotExist(err) {
		t.Fatalf("empty pending subdir stayed after sync: %v", err)
	}
	if view := m.view(); strings.Contains(view, "unsaved") {
		t.Fatalf("stale unsaved marker in view:\n%s", view)
	}
}

func TestReopeningPendingDocOfflineUsesLocalEditsAndFailedEditorKeepsThem(t *testing.T) {
	m, fs, _ := openWithFaults(t)
	put(t, "notes.md", "remote v1")
	m.reload()
	m.settle()

	m.editor = func(path string) *exec.Cmd {
		fs.setOffline(true)
		return exec.Command("sh", "-c", `printf 'draft 1' > "$1"`, "sh", path)
	}
	press(m, "l")

	// Re-open while still offline; editor sees draft 1, then exits non-zero.
	var saw string
	m.editor = func(path string) *exec.Cmd {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		saw = string(b)
		return exec.Command("sh", "-c", `printf 'corrupted' > "$1"; exit 2`, "sh", path)
	}
	press(m, "l")
	if saw != "draft 1" {
		t.Fatalf("editor opened %q, want draft 1", saw)
	}

	// Re-open again while still offline: previous draft 1 must still be intact,
	// and a second edit updates the pending copy.
	m.editor = func(path string) *exec.Cmd {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		saw = string(b)
		return exec.Command("sh", "-c", `printf 'draft 2' > "$1"`, "sh", path)
	}
	press(m, "l")
	if saw != "draft 1" {
		t.Fatalf("after failed editor, reopened %q, want draft 1", saw)
	}

	// Come back online and open without making further edits: pending doc still syncs.
	fs.setOffline(false)
	m.editor = func(path string) *exec.Cmd {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		saw = string(b)
		return exec.Command("true")
	}
	press(m, "l")
	if saw != "draft 2" {
		t.Fatalf("reopened online with %q, want draft 2", saw)
	}
	if got := body(t, "notes.md"); m.alarm || got != "draft 2" {
		t.Fatalf("alarm=%v status=%q body=%q", m.alarm, m.status, got)
	}

	if len(m.pending) != 0 {
		t.Fatalf("pending still present after save: %v", m.pending)
	}
}

func TestOfflineListingKeepsPendingDocsNavigable(t *testing.T) {
	m, fs, _ := openWithFaults(t)
	put(t, "taxes/plan.md", "v1")
	m.reload()
	m.settle()
	press(m, "l")
	m.editor = func(path string) *exec.Cmd {
		fs.setOffline(true)
		return exec.Command("sh", "-c", `printf 'offline edits' > "$1"`, "sh", path)
	}
	press(m, "l")

	// Start a fresh model while still offline; pending doc must still be listed
	// and navigable from the root.
	m2 := newModel()
	m2.store = fs
	m2.reload()
	m2.settle()
	if names(m2) != "taxes/" {
		t.Fatalf("offline root rows = %q, want taxes/", names(m2))
	}
	press(m2, "l")
	if m2.prefix != "taxes" || names(m2) != "plan.md" {
		t.Fatalf("offline subdir prefix=%q rows=%q", m2.prefix, names(m2))
	}
}

func TestPendingDocBlocksDeleteRenameAndMove(t *testing.T) {
	m, fs, _ := openWithFaults(t)
	put(t, "taxes/plan.md", "v1")
	m.reload()
	m.settle()

	press(m, "l")
	m.editor = func(path string) *exec.Cmd {
		fs.setOffline(true)
		return exec.Command("sh", "-c", `printf 'unsaved' > "$1"`, "sh", path)
	}
	press(m, "l")
	fs.setOffline(false)

	// On the pending document itself: dd, r, m must all be refused.
	for _, seq := range [][]string{{"d", "d"}, {"r"}, {"m"}} {
		m.alarm, m.status = false, ""
		press(m, seq...)
		if !m.alarm || !strings.Contains(m.status, "unsaved changes") {
			t.Fatalf("seq %v did not refuse pending doc: alarm=%v status=%q", seq, m.alarm, m.status)
		}
		if m.field != fieldNone {
			t.Fatalf("seq %v opened prompt %v on pending doc", seq, m.field)
		}
	}

	// On the parent directory containing a pending doc: dd and r must be refused.
	press(m, "h")
	for _, seq := range [][]string{{"d", "d"}, {"r"}} {
		m.alarm, m.status = false, ""
		press(m, seq...)
		if !m.alarm || !strings.Contains(m.status, "unsaved changes") {
			t.Fatalf("seq %v did not refuse dir with pending doc: alarm=%v status=%q", seq, m.alarm, m.status)
		}
	}
	if _, ok := m.outbox.path("taxes/plan.md"); !ok {
		t.Fatal("pending file should remain intact after refused mutations")
	}
}

func TestTempFileIsKeptIfLocalOutboxSaveFails(t *testing.T) {
	m, fs, _ := openWithFaults(t)
	put(t, "notes.md", "old")
	m.reload()
	m.settle()
	m.outbox = outbox{} // simulate missing/unusable outbox directory
	m.editor = func(path string) *exec.Cmd {
		fs.setOffline(true)
		return exec.Command("sh", "-c", `printf 'precious edits' > "$1"`, "sh", path)
	}
	press(m, "l")
	if !m.alarm || !strings.Contains(m.status, "file left at ") {
		t.Fatalf("expected fallback temp path in status, got alarm=%v status=%q", m.alarm, m.status)
	}
	_, keptPath, _ := strings.Cut(m.status, "file left at ")
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(keptPath)) })
	data, err := os.ReadFile(keptPath)
	if err != nil {
		t.Fatalf("fallback temp file missing at %s: %v", keptPath, err)
	}
	if string(data) != "precious edits" {
		t.Fatalf("fallback temp file body = %q", string(data))
	}
}

type fakeScreen struct {
	keys   chan string
	paints chan string
}

func (s *fakeScreen) size() (int, int) { return 80, 24 }
func (s *fakeScreen) paint(frame string) {
	select {
	case s.paints <- frame:
	default:
	}
}
func (s *fakeScreen) readKey() (string, error) {
	return <-s.keys, nil
}

func TestLoopAutoSyncsPendingOnOpenAndOnRetryTick(t *testing.T) {
	// Case 1: Startup auto-sync uploads pending file as soon as screen opens online.
	m, fs, _ := openWithFaults(t)
	put(t, "notes.md", "v1")
	m.reload()
	m.settle()
	m.editor = func(path string) *exec.Cmd {
		fs.setOffline(true)
		return exec.Command("sh", "-c", `printf 'synced on open' > "$1"`, "sh", path)
	}
	press(m, "l")
	fs.setOffline(false)

	reopened := newModel()
	reopened.store = fs
	reopened.retryEvery = 0
	scr := &fakeScreen{keys: make(chan string, 1), paints: make(chan string, 16)}
	done := make(chan error, 1)
	go func() { done <- reopened.loop(scr) }()

	deadline := time.After(2 * time.Second)
	for {
		select {
		case frame := <-scr.paints:
			if strings.Contains(frame, "synced /notes.md") {
				scr.keys <- "q"
				if err := <-done; err != nil {
					t.Fatal(err)
				}
				goto syncedOnOpenOK
			}
		case <-deadline:
			scr.keys <- "q"
			<-done
			t.Fatal("timed out waiting for startup auto-sync")
		}
	}
syncedOnOpenOK:
	if got := body(t, "notes.md"); got != "synced on open" {
		t.Fatalf("remote body after startup auto-sync = %q", got)
	}

	// Case 2: Periodic retry sync while open uploads once connectivity returns.
	m2, fs2, _ := openWithFaults(t)
	put(t, "notes.md", "v1")
	m2.reload()
	m2.settle()
	m2.editor = func(path string) *exec.Cmd {
		fs2.setOffline(true)
		return exec.Command("sh", "-c", `printf 'synced by tick' > "$1"`, "sh", path)
	}
	press(m2, "l")

	watcher := newModel()
	watcher.store = fs2
	watcher.retryEvery = 5 * time.Millisecond
	scr2 := &fakeScreen{keys: make(chan string, 1), paints: make(chan string, 16)}
	done2 := make(chan error, 1)
	go func() { done2 <- watcher.loop(scr2) }()

	// Wait for the initial offline paint, then bring the store back online.
	<-scr2.paints
	fs2.setOffline(false)

	deadline2 := time.After(2 * time.Second)
	for {
		select {
		case frame := <-scr2.paints:
			if strings.Contains(frame, "synced /notes.md") {
				scr2.keys <- "q"
				if err := <-done2; err != nil {
					t.Fatal(err)
				}
				if got := body(t, "notes.md"); got != "synced by tick" {
					t.Fatalf("remote body after retry tick = %q", got)
				}
				return
			}
		case <-deadline2:
			scr2.keys <- "q"
			<-done2
			t.Fatal("timed out waiting for periodic retry sync")
		}
	}
}
