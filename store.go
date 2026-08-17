package heartbeat

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

type Repository interface {
	Get(context.Context, string) (Session, error)
	Put(context.Context, Session) error
	List(context.Context) ([]Session, error)
	DeleteIfExpired(context.Context, string, time.Time, time.Time) (bool, error)
}

type MemoryStore struct {
	mu       sync.RWMutex
	sessions map[string]Session
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{sessions: make(map[string]Session)} }
func (s *MemoryStore) Get(_ context.Context, id string) (Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.sessions[id]
	if !ok {
		return Session{}, fmt.Errorf("%w: %s", ErrSessionNotFound, id)
	}
	return value.Clone(), nil
}
func (s *MemoryStore) Put(_ context.Context, value Session) error {
	if value.ID == "" {
		return ErrInvalidBeat
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[value.ID] = value.Clone()
	return nil
}
func (s *MemoryStore) List(context.Context) ([]Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Session, 0, len(s.sessions))
	for _, value := range s.sessions {
		values = append(values, value.Clone())
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values, nil
}
func (s *MemoryStore) DeleteIfExpired(_ context.Context, id string, observedBeat, cutoff time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.sessions[id]
	if !ok {
		return false, nil
	}
	if !current.LastBeatAt.Equal(observedBeat) || current.LastBeatAt.After(cutoff) {
		return false, nil
	}
	delete(s.sessions, id)
	return true, nil
}
