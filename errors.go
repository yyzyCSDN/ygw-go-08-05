package heartbeat

import "errors"

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrStaleHeartbeat  = errors.New("heartbeat sequence is not newer")
	ErrInvalidBeat     = errors.New("invalid heartbeat")
)
