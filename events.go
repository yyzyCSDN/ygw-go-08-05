package heartbeat

import "sync"

type Event struct {
	SessionID string
	Sequence  int64
	State     State
}
type Listener func(Event)
type Events struct {
	mu        sync.RWMutex
	next      int
	listeners map[int]Listener
}

func NewEvents() *Events { return &Events{listeners: make(map[int]Listener)} }
func (e *Events) Subscribe(listener Listener) func() {
	e.mu.Lock()
	id := e.next
	e.next++
	e.listeners[id] = listener
	e.mu.Unlock()
	return func() { e.mu.Lock(); delete(e.listeners, id); e.mu.Unlock() }
}
func (e *Events) Publish(event Event) {
	e.mu.RLock()
	listeners := make([]Listener, 0, len(e.listeners))
	for _, listener := range e.listeners {
		listeners = append(listeners, listener)
	}
	e.mu.RUnlock()
	for _, listener := range listeners {
		listener(event)
	}
}
