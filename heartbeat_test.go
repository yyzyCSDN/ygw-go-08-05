package heartbeat

import (
	"context"
	"testing"
	"time"
)

type legacyRepository struct {
	session Session
}

func (r *legacyRepository) Get(context.Context, string) (Session, error) {
	return r.session, nil
}

func (r *legacyRepository) Put(_ context.Context, session Session) error {
	r.session = session
	return nil
}

func (r *legacyRepository) List(context.Context) ([]Session, error) {
	return []Session{r.session}, nil
}

func (r *legacyRepository) DeleteIfExpired(context.Context, string, time.Time, time.Time) (bool, error) {
	return false, nil
}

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
func TestStaleSequenceIsRejected(t *testing.T) {
	store := NewMemoryStore()
	service := NewService(store, NewHistoryStore(2))
	_ = service.Register(context.Background(), Session{ID: "s1", UserID: "ana", Sequence: 2})
	if err := service.Record(context.Background(), Beat{SessionID: "s1", At: time.Now().UnixNano(), Sequence: 2}); err == nil {
		t.Fatal("stale sequence accepted")
	}
}

func TestRecordHeartbeatInitializesMissingAttributes(t *testing.T) {
	start := time.Unix(100, 0)
	repo := &legacyRepository{session: Session{
		ID:         "legacy",
		UserID:     "ana",
		StartedAt:  start,
		LastBeatAt: start,
	}}
	service := NewService(repo, NewHistoryStore(4))
	if err := service.Record(context.Background(), Beat{
		SessionID: "legacy",
		At:        start.Add(time.Second).UnixNano(),
		Sequence:  1,
		Transport: "poll",
	}); err != nil {
		t.Fatal(err)
	}
	if repo.session.Attributes["last_transport"] != "poll" {
		t.Fatalf("transport metadata missing: %#v", repo.session.Attributes)
	}
	if repo.session.Sequence != 1 || !repo.session.LastBeatAt.Equal(start.Add(time.Second)) {
		t.Fatalf("heartbeat state not updated: %#v", repo.session)
	}
}
