package service

import (
	"testing"
	"time"
)

func TestKickQueueSpecificAndAll(t *testing.T) {
	kickMu.Lock()
	kickQueue = make(map[string]*kickEntry)
	kickMu.Unlock()

	// Specific connection IDs
	KickPeer("peer-1", 101, 102)
	kicks := TakeKicks("peer-1", []int32{101, 103})
	if len(kicks) != 2 {
		t.Fatalf("expected 2 kicks, got %v", kicks)
	}
	// Consumed once
	if rem := TakeKicks("peer-1", []int32{101}); len(rem) != 0 {
		t.Fatalf("expected queue empty after take, got %v", rem)
	}

	// Kick all active connections
	KickPeer("peer-2")
	// If peer reports no conns yet, keep queued
	if rem := TakeKicks("peer-2", nil); len(rem) != 0 {
		t.Fatalf("expected nil when activeConns empty, got %v", rem)
	}
	// Once peer reports active conns, return all of them
	all := TakeKicks("peer-2", []int32{201, 202})
	if len(all) != 2 || all[0] != 201 || all[1] != 202 {
		t.Fatalf("expected [201 202], got %v", all)
	}

	// Expired entry should be dropped
	kickMu.Lock()
	kickQueue["peer-expired"] = &kickEntry{
		all:     true,
		connIDs: make(map[int32]struct{}),
		expires: time.Now().Add(-time.Second),
	}
	kickMu.Unlock()
	if exp := TakeKicks("peer-expired", []int32{1}); len(exp) != 0 {
		t.Fatalf("expected expired kick to be ignored, got %v", exp)
	}
}
