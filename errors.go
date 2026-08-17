package heartbeat

import "errors"

var (
	ErrSessionNotFound       = errors.New("session not found")
	ErrRepositoryUnavailable = errors.New("session repository unavailable")
	ErrStaleHeartbeat        = errors.New("heartbeat sequence is not newer")
	ErrInvalidBeat           = errors.New("invalid heartbeat")
)
