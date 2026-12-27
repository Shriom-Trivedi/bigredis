package kv

import (
	"fmt"
	"strconv"
	"sync"

	"sort"

	"github.com/Shriom-Trivedi/bigredis/errorUtils"
	"github.com/Shriom-Trivedi/bigredis/store"
)

var _ store.Storer = (*Store)(nil) // checks if the store implements storer on compilation

type Store struct {
	mu      sync.RWMutex
	data    map[string]string
	maxSize int // 0 = unlimited
}

func NewStore(maxSize int) *Store {
	return &Store{
		data:    make(map[string]string),
		maxSize: maxSize,
	}
}

func (s *Store) Get(key string) (string, error) {

	if key == "" {
		return "", errorUtils.ErrEmptyKey
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	val, ok := s.data[key]

	if !ok {
		return "", errorUtils.ErrKeyNotFound
	}

	return val, nil
}

func (s *Store) Set(key, value string) error {
	if key == "" {
		return errorUtils.ErrEmptyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.data[key]

	// We are at capacity && is this a new key
	if s.maxSize > 0 && len(s.data) >= s.maxSize && !exists {
		// throw error
		return fmt.Errorf("Set(%q): %w", key, errorUtils.ErrStoreFull)
	}

	s.data[key] = value

	return nil
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, key)
}

// returns length of store
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.data)
}

// Keys returns every key in the store present currently. sorted alphabetically.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.data))

	// sort them alphabetically
	for k := range s.data {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return keys
}

// Returns an independent copy of Store
func (s *Store) Clone() *Store {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cp := &Store{
		data:    make(map[string]string, len(s.data)),
		maxSize: s.maxSize,
	}

	for key, value := range s.data {
		cp.data[key] = value
	}

	return cp
}

func (s *Store) Incr(key string) (int, error) {
	if key == "" {
		return 0, errorUtils.ErrEmptyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// READ
	current := 0
	if rawStr, ok := s.data[key]; ok {
		v, err := strconv.Atoi(rawStr) // string -> int
		if err != nil {
			return 0, fmt.Errorf("INCR %q: %w", key, err)
		}

		current = v
	}

	// MODIFY
	current++

	// WRITE
	s.data[key] = strconv.Itoa(current)

	return current, nil
}
