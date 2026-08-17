package heartbeat

import "sync"

type MetricsSnapshot struct{ Accepted, Rejected, Expired uint64 }
type Metrics struct {
	mu                          sync.Mutex
	accepted, rejected, expired uint64
}

func NewMetrics() *Metrics   { return &Metrics{} }
func (m *Metrics) Accepted() { m.mu.Lock(); m.accepted++; m.mu.Unlock() }
func (m *Metrics) Rejected() { m.mu.Lock(); m.rejected++; m.mu.Unlock() }
func (m *Metrics) Expired()  { m.mu.Lock(); m.expired++; m.mu.Unlock() }
func (m *Metrics) Snapshot() MetricsSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return MetricsSnapshot{m.accepted, m.rejected, m.expired}
}
