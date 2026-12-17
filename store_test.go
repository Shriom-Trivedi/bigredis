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
	 want:= []string{"alpha", "bravo", "charlie"}

	 if !reflect.DeepEqual(got, want) {
		t.Errorf("Keys() = %v, want %v", got, want)
	 }
}