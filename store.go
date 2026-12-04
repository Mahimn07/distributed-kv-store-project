package main

// Store keeps string values in memory, indexed by string keys.
type Store struct {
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
	s.items[key] = value
}

// Get returns the value for key and whether that key exists.
func (s *Store) Get(key string) (string, bool) {
	value, found := s.items[key]
	return value, found
}

// Delete removes key if it exists. Deleting a missing key is safe.
func (s *Store) Delete(key string) {
	delete(s.items, key)
}

// Counts no of key value pair in map
func (s *Store) Count() int {
	return len(s.items)
}
