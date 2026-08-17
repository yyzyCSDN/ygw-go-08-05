package heartbeat

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errMonitorRepository = errors.New("heartbeat store offline")

type monitorFailureRepo struct{}

func (monitorFailureRepo) Get(context.Context, string) (Session, error) {
	return Session{}, errMonitorRepository
}
func (monitorFailureRepo) Put(context.Context, Session) error      { return errMonitorRepository }
func (monitorFailureRepo) List(context.Context) ([]Session, error) { return nil, errMonitorRepository }
func (monitorFailureRepo) DeleteIfExpired(context.Context, string, time.Time, time.Time) (bool, error) {
	return false, errMonitorRepository
}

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

func TestStatusPreservesRepositoryFailure(t *testing.T) {
	monitor := NewMonitor(monitorFailureRepo{}, Policy{}, NewMetrics())
	_, err := monitor.Status(context.Background(), "desk-17", time.Now())
	if err == nil || !errors.Is(err, errMonitorRepository) {
		t.Fatalf("repository failure was misclassified: %v", err)
	}
}
