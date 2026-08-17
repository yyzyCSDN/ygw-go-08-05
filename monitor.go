package heartbeat

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Monitor struct {
	repo    Repository
	policy  Policy
	metrics *Metrics
}

func NewMonitor(repo Repository, policy Policy, metrics *Metrics) *Monitor {
	return &Monitor{repo: repo, policy: policy, metrics: metrics}
}
func (m *Monitor) Status(ctx context.Context, id string, now time.Time) (State, error) {
	session, err := m.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			// The session genuinely does not exist: preserve the original
			// not-found semantics so callers can match it with errors.Is.
			return "", fmt.Errorf("%w: %s", ErrSessionNotFound, id)
		}
		// The repository itself failed to read (e.g. it is temporarily
		// unavailable). Surface this as a distinct, identifiable cause so a
		// transient store outage is not mistaken for a deleted session; the
		// underlying error is preserved for the caller to inspect.
		return "", fmt.Errorf("%w: %s: %w", ErrRepositoryUnavailable, id, err)
	}
	return m.policy.State(session, now), nil
}
func (m *Monitor) Sweep(ctx context.Context, now time.Time) (int, error) {
	sessions, err := m.repo.List(ctx)
	if err != nil {
		return 0, err
	}
	cutoff := now.Add(-m.policy.ExpireAfter)
	removed := 0
	for _, session := range sessions {
		if m.policy.State(session, now) != StateExpired {
			continue
		}
		deleted, err := m.repo.DeleteIfExpired(ctx, session.ID, session.LastBeatAt, cutoff)
		if err != nil {
			return removed, err
		}
		if deleted {
			removed++
			m.metrics.Expired()
		}
	}
	return removed, nil
}
