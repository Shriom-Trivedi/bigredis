package main

import (
	"reflect"
	"testing"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore()
	store.Set("charlie", "3")
	store.Set("alpha", "2")
	store.Set("bravo", "1")

	got := store.Keys()
	want := []string{"alpha", "bravo", "charlie"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Keys() = %v, want %v", got, want)
	}
}

func TestKeys_EmptyStore(t *testing.T) {
	store := NewStore()
	got := store.Keys()

	if len(got) != 0 {
		t.Errorf("Keys() on empty store = %v, want empty slice", got)
	}
}

func TestSetGet_RoundTrip(t *testing.T) {
	store := NewStore()
	str := "Hello world"
	store.Set("A", str)

	if value, err := store.Get("A"); err != nil || value != str {
		t.Error("Get() failed")
	}

	// reverse assert
 	if value, err := store.Get("Z"); err == nil || value != "" {
		t.Error("Get() is failed")
	}
}