package service

import (
	"sync"
	"time"
)

const kickEntryTTL = 2 * time.Minute

type kickEntry struct {
	all     bool
	connIDs map[int32]struct{}
	expires time.Time
}

var (
	kickMu    sync.Mutex
	kickQueue = make(map[string]*kickEntry)
)

// KickPeer queues a disconnect instruction for a RustDesk peer ID so its next
// /api/heartbeat response instructs the client to drop active sessions.
// If connIDs is empty, all active connections reported by the peer are dropped.
func KickPeer(peerID string, connIDs ...int32) {
	if peerID == "" {
		return
	}
	kickMu.Lock()
	defer kickMu.Unlock()

	now := time.Now()
	e, ok := kickQueue[peerID]
	if !ok || now.After(e.expires) {
		e = &kickEntry{connIDs: make(map[int32]struct{})}
		kickQueue[peerID] = e
	}
	e.expires = now.Add(kickEntryTTL)
	if len(connIDs) == 0 {
		e.all = true
		return
	}
	for _, id := range connIDs {
		e.connIDs[id] = struct{}{}
	}
}

// TakeKicks consumes any pending disconnect requests for peerID, returning the
// connection IDs to include in the heartbeat "disconnect" array.
func TakeKicks(peerID string, activeConns []int32) []int32 {
	if peerID == "" {
		return nil
	}
	kickMu.Lock()
	defer kickMu.Unlock()

	e, ok := kickQueue[peerID]
	if !ok {
		return nil
	}
	if time.Now().After(e.expires) {
		delete(kickQueue, peerID)
		return nil
	}

	if e.all {
		if len(activeConns) == 0 {
			// Keep the kick queued briefly until the peer reports active conns or TTL expires.
			return nil
		}
		delete(kickQueue, peerID)
		out := make([]int32, len(activeConns))
		copy(out, activeConns)
		return out
	}

	if len(e.connIDs) == 0 {
		delete(kickQueue, peerID)
		return nil
	}
	out := make([]int32, 0, len(e.connIDs))
	for id := range e.connIDs {
		out = append(out, id)
	}
	delete(kickQueue, peerID)
	return out
}
