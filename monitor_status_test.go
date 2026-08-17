package heartbeat

import (
	"context"
	"errors"
	"testing"
	"time"
)

// errStoreDown models the concrete failure a backing store reports when it is
// temporarily unavailable. It is intentionally distinct from ErrSessionNotFound
// so the regression test can assert the caller can still identify the cause.
var errStoreDown = errors.New("store temporarily unavailable")

// flakyStore is a Repository stub whose Get path can fail on demand. The other
// methods are not exercised by Status and return zero values.
type flakyStore struct {
	getErr error
}

func (f *flakyStore) Get(context.Context, string) (Session, error) { return Session{}, f.getErr }
func (f *flakyStore) Put(context.Context, Session) error           { return nil }
func (f *flakyStore) List(context.Context) ([]Session, error)      { return nil, nil }
func (f *flakyStore) DeleteIfExpired(context.Context, string, time.Time, time.Time) (bool, error) {
	return false, nil
}

// TestStatusMissingSessionPreservesNotFoundSemantics locks in the original
// behavior: a session that genuinely does not exist must still be reported as
// ErrSessionNotFound, and must not be misclassified as a repository outage.
func TestStatusMissingSessionPreservesNotFoundSemantics(t *testing.T) {
	store := NewMemoryStore()
	monitor := NewMonitor(store, Policy{StaleAfter: 5 * time.Second, ExpireAfter: 30 * time.Second}, NewMetrics())

	_, err := monitor.Status(context.Background(), "desk-17", time.Unix(1000, 0))

	if err == nil {
		t.Fatal("expected error for missing session, got nil")
	}
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("missing session must preserve ErrSessionNotFound semantics, got %v", err)
	}
	if errors.Is(err, ErrRepositoryUnavailable) {
		t.Fatalf("missing session must not be reported as repository unavailable, got %v", err)
	}
}

// TestStatusRepositoryFailureDoesNotMaskAsNotFound reproduces the regression:
// when the backing store is temporarily unavailable, Status must surface a
// distinct, identifiable cause instead of the generic "session not found", so a
// still-online session is not mistaken for deleted.
func TestStatusRepositoryFailureDoesNotMaskAsNotFound(t *testing.T) {
	store := &flakyStore{getErr: errStoreDown}
	monitor := NewMonitor(store, Policy{StaleAfter: 5 * time.Second, ExpireAfter: 30 * time.Second}, NewMetrics())

	_, err := monitor.Status(context.Background(), "desk-17", time.Unix(1000, 0))

	if err == nil {
		t.Fatal("expected error for unavailable repository, got nil")
	}
	if errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("repository outage must not be masked as ErrSessionNotFound, got %v", err)
	}
	if !errors.Is(err, ErrRepositoryUnavailable) {
		t.Fatalf("repository outage must be identifiable via ErrRepositoryUnavailable, got %v", err)
	}
	if !errors.Is(err, errStoreDown) {
		t.Fatalf("repository outage must preserve the underlying cause, got %v", err)
	}
}

// TestStatusReportsAliveSessionWhenRepositoryHealthy guards the happy path so
// the fix does not regress normal liveness classification.
func TestStatusReportsAliveSessionWhenRepositoryHealthy(t *testing.T) {
	store := NewMemoryStore()
	now := time.Unix(1000, 0)
	if err := store.Put(context.Background(), Session{ID: "desk-17", UserID: "ana", LastBeatAt: now.Add(-time.Second)}); err != nil {
		t.Fatal(err)
	}
	monitor := NewMonitor(store, Policy{StaleAfter: 5 * time.Second, ExpireAfter: 30 * time.Second}, NewMetrics())

	state, err := monitor.Status(context.Background(), "desk-17", now)
	if err != nil {
		t.Fatalf("expected no error for healthy session, got %v", err)
	}
	if state != StateAlive {
		t.Fatalf("expected alive state, got %s", state)
	}
}
