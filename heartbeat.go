package heartbeat

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	repo    Repository
	history *HistoryStore
	events  *Events
	metrics *Metrics
}

func NewService(repo Repository, history *HistoryStore) *Service {
	return &Service{repo: repo, history: history, events: NewEvents(), metrics: NewMetrics()}
}
func (s *Service) Events() *Events          { return s.events }
func (s *Service) Metrics() MetricsSnapshot { return s.metrics.Snapshot() }
func (s *Service) Register(ctx context.Context, session Session) error {
	if session.ID == "" || session.UserID == "" {
		return ErrInvalidBeat
	}
	if session.StartedAt.IsZero() {
		session.StartedAt = time.Now()
	}
	if session.LastBeatAt.IsZero() {
		session.LastBeatAt = session.StartedAt
	}
	return s.repo.Put(ctx, session)
}
func (s *Service) Record(ctx context.Context, beat Beat) error {
	if beat.SessionID == "" || beat.Sequence < 1 {
		return ErrInvalidBeat
	}
	session, err := s.repo.Get(ctx, beat.SessionID)
	if err != nil {
		s.metrics.Rejected()
		return err
	}
	if beat.Sequence <= session.Sequence {
		s.metrics.Rejected()
		return fmt.Errorf("%w: have %d got %d", ErrStaleHeartbeat, session.Sequence, beat.Sequence)
	}
	at := time.Unix(0, beat.At)
	if at.IsZero() {
		at = time.Now()
	}
	// Restored sessions may predate the attributes field and arrive with a nil
	// map (e.g. decoded from records stored without it). Initialize it so the
	// beat is recorded instead of panicking, while preserving any attributes
	// that were already present.
	if session.Attributes == nil {
		session.Attributes = make(map[string]string)
	}
	session.Attributes["last_transport"] = beat.Transport
	session.LastBeatAt = at
	session.Sequence = beat.Sequence
	if err := s.repo.Put(ctx, session); err != nil {
		s.metrics.Rejected()
		return err
	}
	s.history.Append(beat)
	s.metrics.Accepted()
	s.events.Publish(Event{SessionID: session.ID, Sequence: beat.Sequence, State: StateAlive})
	return nil
}
