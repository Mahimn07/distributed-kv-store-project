package main

import "sync"

// Store keeps string values in memory, indexed by string keys.
type Store struct {
	mu    sync.Mutex
	items map[string]string
}

// NewStore creates an empty Store ready to use.
func NewStore() *Store {
	return &Store{
		items: make(map[string]string),
	}
}

// Put saves value under key, replacing any previous value for that key.
func (s *Store) Put(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items[key] = value
}

// Get returns the value for key and whether that key exists.
func (s *Store) Get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	value, found := s.items[key]
	return value, found
}

// Delete removes key if it exists. Deleting a missing key is safe.
func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.items, key)
}

// Count returns the number of key-value pairs in the Store.
func (s *Store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return len(s.items)
}
