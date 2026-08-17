package main

import (
	"context"
	heartbeat "example.com/session-heartbeat-monitor"
	"fmt"
	"time"
)

func main() {
	ctx := context.Background()
	store := heartbeat.NewMemoryStore()
	history := heartbeat.NewHistoryStore(8)
	service := heartbeat.NewService(store, history)
	start := time.Unix(100, 0)
	if err := service.Register(ctx, heartbeat.Session{ID: "desk-17", UserID: "ana", StartedAt: start}); err != nil {
		panic(err)
	}
	if err := service.Record(ctx, heartbeat.Beat{SessionID: "desk-17", At: start.Add(time.Second).UnixNano(), Sequence: 1, Transport: "websocket"}); err != nil {
		panic(err)
	}
	session, _ := store.Get(ctx, "desk-17")
	fmt.Printf("session %s heartbeat %d via %s\n", session.ID, session.Sequence, session.Attributes["last_transport"])
}
