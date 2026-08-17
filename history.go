package heartbeat

import "sync"

type Beat struct {
	SessionID string `json:"session_id"`
	At        int64  `json:"at_unix_nano"`
	Sequence  int64  `json:"sequence"`
	Transport string `json:"transport"`
}
type HistoryStore struct {
	mu    sync.RWMutex
	limit int
	beats map[string][]Beat
}

func NewHistoryStore(limit int) *HistoryStore {
	if limit < 1 {
		limit = 1
	}
	return &HistoryStore{limit: limit, beats: make(map[string][]Beat)}
}
func (h *HistoryStore) Append(beat Beat) {
	h.mu.Lock()
	defer h.mu.Unlock()
	values := append(h.beats[beat.SessionID], beat)
	if len(values) > h.limit {
		values = append([]Beat(nil), values[len(values)-h.limit:]...)
	}
	h.beats[beat.SessionID] = values
}
func (h *HistoryStore) Recent(id string, limit int) []Beat {
	h.mu.RLock()
	defer h.mu.RUnlock()
	values := h.beats[id]
	if limit < 0 {
		limit = 0
	}
	// Clamp to what is actually available. Append already trims stored beats to
	// h.limit, so len(values) never exceeds the window; clamping here covers both
	// "requested beyond current count" and "requested beyond window capacity"
	// without underflowing the slice expression below.
	if limit > len(values) {
		limit = len(values)
	}
	return append([]Beat(nil), values[len(values)-limit:]...)
}
