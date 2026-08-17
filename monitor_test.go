package heartbeat

import (
	"bytes"
	"context"
	"net/http"
	"testing"
	"time"
)

type trackingResponseBody struct {
	*bytes.Reader
	closed bool
}

func (b *trackingResponseBody) Close() error {
	b.closed = true
	return nil
}

type rejectedReportTransport struct{ body *trackingResponseBody }

func (t rejectedReportTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: t.body}, nil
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

func TestRejectedReportResponseIsClosed(t *testing.T) {
	body := &trackingResponseBody{Reader: bytes.NewReader([]byte("unavailable"))}
	reporter := Reporter{Endpoint: "http://heartbeat.invalid/report", Transport: rejectedReportTransport{body: body}}
	if err := reporter.Report(context.Background(), []Session{{ID: "s1"}}); err == nil {
		t.Fatal("non-success response should fail")
	}
	if !body.closed {
		t.Fatal("non-success heartbeat report body was left open")
	}
}
