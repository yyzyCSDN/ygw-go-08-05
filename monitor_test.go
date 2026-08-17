package heartbeat

import (
	"context"
	"testing"
	"time"
)

func TestSweepRemovesOnlyExpiredSessions(t *testing.T) {
	store := NewMemoryStore()
	now := time.Unix(1000, 0)
	_ = store.Put(context.Background(), Session{ID: "old", UserID: "a", LastBeatAt: now.Add(-time.Minute)})
	_ = store.Put(context.Background(), Session{ID: "new", UserID: "b", LastBeatAt: now.Add(-time.Second)})
	metrics := NewMetrics()
	monitor := NewMonitor(store, Policy{StaleAfter: 5 * time.Second, ExpireAfter: 30 * time.Second}, metrics)
	removed, err := monitor.Sweep(context.Background(), now)
	if err != nil || removed != 1 {
		t.Fatalf("removed=%d err=%v", removed, err)
	}
	if _, err := store.Get(context.Background(), "new"); err != nil {
		t.Fatal("fresh session removed")
	}
}

func TestDeleteIfExpiredPreservesRefreshedSession(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	old := time.Unix(100, 0)
	if err := store.Put(ctx, Session{ID: "s1", UserID: "ana", LastBeatAt: old, Sequence: 1}); err != nil {
		t.Fatal(err)
	}
	observed, err := store.Get(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	refreshed := observed.Clone()
	refreshed.LastBeatAt = old.Add(time.Minute)
	refreshed.Sequence = 2
	if err := store.Put(ctx, refreshed); err != nil {
		t.Fatal(err)
	}

	deleted, err := store.DeleteIfExpired(ctx, "s1", observed.LastBeatAt, old.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if deleted {
		t.Fatal("stale sweep snapshot deleted a refreshed session")
	}
	current, err := store.Get(ctx, "s1")
	if err != nil || current.Sequence != 2 {
		t.Fatalf("refreshed session missing: %#v err=%v", current, err)
	}
}
