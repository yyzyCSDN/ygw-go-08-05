package heartbeat

import "time"

type Policy struct {
	StaleAfter  time.Duration
	ExpireAfter time.Duration
}

func (p Policy) State(session Session, now time.Time) State {
	age := now.Sub(session.LastBeatAt)
	if p.ExpireAfter > 0 && age >= p.ExpireAfter {
		return StateExpired
	}
	if p.StaleAfter > 0 && age >= p.StaleAfter {
		return StateStale
	}
	return StateAlive
}
