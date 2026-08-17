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
func TestStaleSequenceIsRejected(t *testing.T) {
	store := NewMemoryStore()
	service := NewService(store, NewHistoryStore(2))
	_ = service.Register(context.Background(), Session{ID: "s1", UserID: "ana", Sequence: 2})
	if err := service.Record(context.Background(), Beat{SessionID: "s1", At: time.Now().UnixNano(), Sequence: 2}); err == nil {
		t.Fatal("stale sequence accepted")
	}
}

func TestRecentClampsOversizedLimit(t *testing.T) {
	history := NewHistoryStore(8)
	history.Append(Beat{SessionID: "s1", Sequence: 1})
	history.Append(Beat{SessionID: "s1", Sequence: 2})

	values := history.Recent("s1", 10)
	if len(values) != 2 || values[0].Sequence != 1 || values[1].Sequence != 2 {
		t.Fatalf("unexpected recent history: %#v", values)
	}
}
