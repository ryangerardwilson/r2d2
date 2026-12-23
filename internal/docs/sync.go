package docs

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// retryEvery is how often the screen retries uploading pending documents while
// it stays open.
const retryEvery = 10 * time.Second

// syncResult is the outcome of one background sync sweep over the outbox.
type syncResult struct {
	manual   bool
	synced   []string
	failed   int
	firstErr error
	offline  bool
}

func (m *model) refreshPending() {
	keys, err := m.outbox.keys()
	if err != nil {
		return
	}
	next := make(map[string]bool, len(keys))
	for _, key := range keys {
		next[key] = true
	}
	m.pending = next
}

func (m *model) pendingKeys() []string {
	if len(m.pending) == 0 {
		return nil
	}
	out := make([]string, 0, len(m.pending))
	for key := range m.pending {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func (m *model) hasPendingFor(row entry) bool {
	if len(m.pending) == 0 {
		return false
	}
	key := join(m.prefix, row.Name)
	if !row.Dir {
		return m.pending[key]
	}
	prefix := key + "/"
	for k := range m.pending {
		if strings.HasPrefix(k, prefix) {
			return true
		}
	}
	return false
}

func pendingBlockMessage(key string) string {
	return fmt.Sprintf("%s has unsaved changes; sync first (s)", shown(key))
}

// startSync uploads every pending document in the background. When manual is
// true, status updates report progress and errors directly to the operator.
func (m *model) startSync(manual bool) {
	m.refreshPending()
	keys := m.pendingKeys()
	if len(keys) == 0 {
		if manual {
			m.say("nothing to sync", false)
		}
		return
	}
	if m.syncing {
		if manual {
			m.syncManual = true
			m.say("syncing unsaved documents...", false)
		}
		return
	}
	m.syncing = true
	m.syncManual = manual
	if manual {
		m.say("syncing unsaved documents...", false)
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.syncCancel = cancel
	ready, st, ob, ch := m.ready, m.store, m.outbox, m.syncs
	go func() {
		ch <- runSync(ctx, ready, st, ob, keys, manual)
	}()
}

func runSync(ctx context.Context, ready bool, st docStore, ob outbox, keys []string, manual bool) syncResult {
	res := syncResult{manual: manual}
	if !ready {
		ensureCtx, cancel := context.WithTimeout(ctx, opTimeout)
		err := st.ensure(ensureCtx)
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return res
			}
			res.failed = len(keys)
			res.firstErr = err
			res.offline = isOffline(err)
			return res
		}
	}
	for _, key := range keys {
		if ctx.Err() != nil {
			break
		}
		path, ok := ob.path(key)
		if !ok {
			continue
		}
		putCtx, cancel := context.WithTimeout(ctx, opTimeout)
		err := st.put(putCtx, path, key)
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			if res.firstErr == nil {
				res.firstErr = err
			}
			res.failed++
			if isOffline(err) {
				res.offline = true
				break
			}
			continue
		}
		_ = ob.remove(key)
		res.synced = append(res.synced, key)
	}
	return res
}

func (m *model) synced(res syncResult) {
	m.syncing = false
	m.syncCancel = nil
	manual := res.manual || m.syncManual
	m.syncManual = false
	m.refreshPending()
	if len(res.synced) > 0 {
		m.ready = true
		m.reload()
		switch {
		case len(m.pending) > 0:
			m.say(fmt.Sprintf("synced %d; %d still unsaved", len(res.synced), len(m.pending)), true)
		case len(res.synced) == 1:
			m.say("synced "+shown(res.synced[0]), false)
		default:
			m.say(fmt.Sprintf("synced %d documents", len(res.synced)), false)
		}
		return
	}
	if manual && res.failed > 0 {
		if res.offline {
			m.say(fmt.Sprintf("offline: %d unsaved; will retry when online", len(m.pending)), true)
		} else {
			m.say(fmt.Sprintf("sync failed: %s", res.firstErr), true)
		}
	}
}

// stopSync cancels any background sync in flight and waits for it to finish so
// interactive opens and shutdown never race with pending files.
func (m *model) stopSync() {
	if !m.syncing {
		return
	}
	if m.syncCancel != nil {
		m.syncCancel()
	}
	res := <-m.syncs
	m.syncing = false
	m.syncCancel = nil
	m.syncManual = false
	m.refreshPending()
	if len(res.synced) > 0 {
		m.ready = true
	}
}
