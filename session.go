package heartbeat

import "time"

type State string

const (
	StateAlive   State = "alive"
	StateStale   State = "stale"
	StateExpired State = "expired"
)

type Session struct {
	ID         string            `json:"id"`
	UserID     string            `json:"user_id"`
	StartedAt  time.Time         `json:"started_at"`
	LastBeatAt time.Time         `json:"last_beat_at"`
	Sequence   int64             `json:"sequence"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

func (s Session) Clone() Session {
	copySession := s
	copySession.Attributes = make(map[string]string, len(s.Attributes))
	for key, value := range s.Attributes {
		copySession.Attributes[key] = value
	}
	return copySession
}
