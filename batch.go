package heartbeat

import "context"

type BatchResult struct {
	Accepted int
	Errors   map[string]error
}

func (s *Service) RecordBatch(ctx context.Context, beats []Beat) BatchResult {
	result := BatchResult{Errors: make(map[string]error)}
	for _, beat := range beats {
		if err := ctx.Err(); err != nil {
			result.Errors[beat.SessionID] = err
			continue
		}
		if err := s.Record(ctx, beat); err != nil {
			result.Errors[beat.SessionID] = err
		} else {
			result.Accepted++
		}
	}
	return result
}
