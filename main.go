package main

import (
	"fmt"
	"sort"
)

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

func (s *Store) Get(key string) (string, bool) {

	val, ok := s.data[key]

	return val, ok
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

func main() {

	store := NewStore()
	store.Set("A", "John Doe")
	store.Set("B", "Ramesh Lalwani")
	store.Set("C", "John Dawnwalker")
	store.Set("D", "Michael Scarn")

	fmt.Println(store)
}
