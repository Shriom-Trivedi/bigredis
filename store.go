package main

import (
	"encoding/base64"
	"fmt"
	"sort"
)
type Store struct {
	data    map[string]string
	maxSize int // 0 = unlimited
}

func NewStore(maxSize int) *Store {
	return &Store{
		data:    make(map[string]string),
		maxSize: maxSize,
	}
}

// Keys returns every key in the store present currently. sorted alphabetically.
func (s *Store) Keys() []string {
	keys := make([]string, 0, len(s.data))

	// sort them alphabetically
	for k := range s.data {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return keys
}

func (s *Store) Get(key string) (string, error) {

	if key == "" {
		return "", ErrEmptyKey
	}

	val, ok := s.data[key]

	if !ok {
		return "", ErrKeyDoesNotExist
	}

	return val, nil
}

func (s *Store) Set(key, value string) error {
	if key == "" {
		return ErrEmptyKey
	}

	_, exists := s.data[key]

	// We are at capacity && is this a new key
	if s.maxSize > 0 && s.Len() >= s.maxSize && !exists {
		// throw error
		return fmt.Errorf("Set(%q): %w", key, ErrStoreFull)
	}

	s.data[key] = value

	return nil
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

// returns length of store
func (s *Store) Len() int {
	return len(s.data)
}

func (s *Store) SetKeyWithEncryption(key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	if err := s.Set(key, encoded); err != nil {
		return "", err
	}
	return s.Get(key)
}
