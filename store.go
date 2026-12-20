package main

import (
	"errors"
	"sort"
)

var ErrKeyDoesNotExist = errors.New("Key does not exist")

type Store struct {
	data map[string]string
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

	val, ok := s.data[key]

	if !ok {
		return "", ErrKeyDoesNotExist
	}

	return val, nil
}

func (s *Store) Set(key, value string) {
	s.data[key] = value
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}