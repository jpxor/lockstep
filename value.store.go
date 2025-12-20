package lockstep

import (
	"sync"
)

type ValueStore struct {
	mu     sync.RWMutex
	values map[string]any
}

func NewValueStore() *ValueStore {
	return &ValueStore{
		values: make(map[string]any),
	}
}

func (s *ValueStore) Get(name string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.values[name]
	return v, ok
}

func (s *ValueStore) Set(name string, v any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[name] = v
}

func (s *ValueStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values = make(map[string]any)
}

func (s *ValueStore) Snapshot() InputSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snapshot := NewValueStore()
	for k, v := range s.values {
		snapshot.values[k] = v
	}
	return snapshot
}

// Namespace returns a namespaced view
func (s *ValueStore) Namespace(name string) StateStore {
	return &NamespaceStore{
		parent: s,
		prefix: name + ".",
	}
}
