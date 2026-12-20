package signal

import (
	"log"
	"sync"
)

// listenerEntry pairs a stable ID with its callback so Disconnect can
// remove exactly one listener without comparing function values (which
// Go does not allow).
type listenerEntry struct {
	id uint64
	fn func(args ...interface{})
}

// Signal represents an event that can be emitted and listened to.
type Signal struct {
	mu        sync.RWMutex
	listeners []listenerEntry
	nextID    uint64
	name      string
}

func NewSignal(name string) *Signal {
	return &Signal{
		name:      name,
		listeners: make([]listenerEntry, 0),
	}
}

// Connect adds a slot (callback) to the signal and returns its listener ID.
// Pass the ID to Disconnect to remove the slot later. Callers that never
// disconnect may ignore the return value.
func (s *Signal) Connect(slot func(args ...interface{})) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	id := s.nextID
	s.listeners = append(s.listeners, listenerEntry{id: id, fn: slot})
	log.Printf("OmniAudio Signal: Connected new slot to signal '%s' (id=%d)", s.name, id)
	return id
}

// Disconnect removes the listener with the given ID. It reports whether a
// listener was actually removed. Disconnecting an unknown or
// already-removed ID is a no-op returning false. The change applies to
// future Emit calls; listeners already posted to the EventLoop still run.
func (s *Signal) Disconnect(id uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, entry := range s.listeners {
		if entry.id == id {
			s.listeners = append(s.listeners[:i], s.listeners[i+1:]...)
			log.Printf("OmniAudio Signal: Disconnected slot id=%d from signal '%s'", id, s.name)
			return true
		}
	}
	return false
}

// Emit triggers all connected slots with the given arguments.
// It executes slots asynchronously by posting them to the OmniAudio EventLoop
// to mirror Qt's queued connections and prevent blocking.
func (s *Signal) Emit(args ...interface{}) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	log.Printf("OmniAudio Signal: Emitting signal '%s' to %d listener(s) via EventLoop", s.name, len(s.listeners))

	el := GetEventLoop()

	for _, entry := range s.listeners {
		// Capture loop variables
		fn := entry.fn
		a := args

		// Post each slot execution to the unified EventLoop
		el.Post(func() {
			fn(a...)
		})
	}
}
