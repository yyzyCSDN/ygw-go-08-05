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
