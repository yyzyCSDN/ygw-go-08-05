package heartbeat

import (
	"context"
	"testing"
	"time"
)

func TestRecordHeartbeatUpdatesSessionAndHistory(t *testing.T) {
	store := NewMemoryStore()
	history := NewHistoryStore(4)
	service := NewService(store, history)
	start := time.Unix(100, 0)
	if err := service.Register(context.Background(), Session{ID: "s1", UserID: "ana", StartedAt: start}); err != nil {
		t.Fatal(err)
	}
	if err := service.Record(context.Background(), Beat{SessionID: "s1", At: start.Add(time.Second).UnixNano(), Sequence: 1, Transport: "websocket"}); err != nil {
		t.Fatal(err)
	}
	session, err := store.Get(context.Background(), "s1")
	if err != nil {
		t.Fatal(err)
	}
	if session.Sequence != 1 || session.Attributes["last_transport"] != "websocket" || len(history.Recent("s1", 2)) != 1 {
		t.Fatalf("unexpected session: %#v", session)
	}
}

// restoredSessionStore mimics a persistent store loaded from records that
// predate the attributes field: Get returns the session verbatim (no Clone),
// so a nil Attributes map survives. MemoryStore masks the bug because its
// Clone allocates the map; a real JSON-backed store does not.
type restoredSessionStore struct {
	current Session
	puts    []Session
}

func (s *restoredSessionStore) Get(_ context.Context, _ string) (Session, error) {
	return s.current, nil
}
func (s *restoredSessionStore) Put(_ context.Context, value Session) error {
	s.puts = append(s.puts, value)
	s.current = value
	return nil
}
func (s *restoredSessionStore) List(context.Context) ([]Session, error) {
	return []Session{s.current}, nil
}
func (s *restoredSessionStore) DeleteIfExpired(context.Context, string, time.Time, time.Time) (bool, error) {
	return false, nil
}

func TestStaleSequenceIsRejected(t *testing.T) {
	store := NewMemoryStore()
	service := NewService(store, NewHistoryStore(2))
	_ = service.Register(context.Background(), Session{ID: "s1", UserID: "ana", Sequence: 2})
	if err := service.Record(context.Background(), Beat{SessionID: "s1", At: time.Now().UnixNano(), Sequence: 2}); err == nil {
		t.Fatal("stale sequence accepted")
	}
}

func TestRecordHeartbeatOnRestoredSessionWithoutAttributes(t *testing.T) {
	restored := Session{
		ID:         "legacy-1",
		UserID:     "ana",
		StartedAt:  time.Unix(100, 0),
		LastBeatAt: time.Unix(100, 0),
		Sequence:   5,
		Attributes: nil,
	}
	store := &restoredSessionStore{current: restored}
	service := NewService(store, NewHistoryStore(4))
	beatAt := time.Unix(200, 0)
	if err := service.Record(context.Background(), Beat{
		SessionID: "legacy-1",
		At:        beatAt.UnixNano(),
		Sequence:  6,
		Transport: "websocket",
	}); err != nil {
		t.Fatal(err)
	}
	if len(store.puts) != 1 {
		t.Fatalf("expected one put, got %d", len(store.puts))
	}
	got := store.puts[0]
	if got.Sequence != 6 {
		t.Errorf("sequence = %d, want 6", got.Sequence)
	}
	if !got.LastBeatAt.Equal(beatAt) {
		t.Errorf("last_beat_at = %v, want %v", got.LastBeatAt, beatAt)
	}
	if got.Attributes["last_transport"] != "websocket" {
		t.Errorf(`last_transport = %q, want "websocket"`, got.Attributes["last_transport"])
	}
}

func TestRecordHeartbeatPreservesExistingAttributes(t *testing.T) {
	restored := Session{
		ID:         "legacy-2",
		UserID:     "ana",
		StartedAt:  time.Unix(100, 0),
		LastBeatAt: time.Unix(100, 0),
		Sequence:   5,
		Attributes: map[string]string{"region": "us-east", "tier": "paid"},
	}
	store := &restoredSessionStore{current: restored}
	service := NewService(store, NewHistoryStore(4))
	beatAt := time.Unix(200, 0)
	if err := service.Record(context.Background(), Beat{
		SessionID: "legacy-2",
		At:        beatAt.UnixNano(),
		Sequence:  6,
		Transport: "grpc",
	}); err != nil {
		t.Fatal(err)
	}
	got := store.puts[0]
	if got.Attributes["last_transport"] != "grpc" {
		t.Errorf(`last_transport = %q, want "grpc"`, got.Attributes["last_transport"])
	}
	if got.Attributes["region"] != "us-east" {
		t.Errorf(`region = %q, want "us-east"`, got.Attributes["region"])
	}
	if got.Attributes["tier"] != "paid" {
		t.Errorf(`tier = %q, want "paid"`, got.Attributes["tier"])
	}
	if len(got.Attributes) != 3 {
		t.Errorf("attributes len = %d, want 3", len(got.Attributes))
	}
}
