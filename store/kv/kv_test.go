package kv

import (
	"errors"
	. "github.com/Shriom-Trivedi/bigredis/errorUtils"

	"reflect"
	"strconv"
	"sync"
	"testing"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore(10)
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
	store := NewStore(10)
	got := store.Keys()

	if len(got) != 0 {
		t.Errorf("Keys() on empty store = %v, want empty slice", got)
	}
}

func TestSetGet_RoundTrip(t *testing.T) {
	store := NewStore(10)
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

func TestSetGet_EmptyKeys(t *testing.T) {
	store := NewStore(10)

	if _, err := store.Get(""); err == nil || !errors.Is(err, ErrEmptyKey) {
		t.Error("Get() failed")
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name      string
		setup     map[string]string
		deleteKey string
		wantLen   int
	}{
		{"deletes existing key", map[string]string{"a": "1", "b": "2"}, "a", 1},
		{"no-op on missing key", map[string]string{"a": "1"}, "x", 1},
		{"no-op on empty store", map[string]string{}, "x", 0},
		{"deletes last remaining key", map[string]string{"only": "value"}, "only", 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore(10)
			for k, v := range tc.setup {
				store.Set(k, v)
			}

			store.Delete(tc.deleteKey)

			if got := len(store.Keys()); got != tc.wantLen {
				t.Errorf("after Delete(%q): Len() = %d, want %d", tc.deleteKey, got, tc.wantLen)
			}

			if _, err := store.Get(tc.deleteKey); err == nil {
				t.Errorf("after Delete(%q): key still present", tc.deleteKey)
			}
		})
	}
}

// Many goroutines increment the same key. If Incr were not atomic, some
// increments would overwrite each other and the total would come up short.
func TestIncr_Concurrent(t *testing.T) {
	store := NewStore(0)
	const hits = 5000

	var wg sync.WaitGroup
	for range hits {
		wg.Go(func() {
			if _, err := store.Incr("pageviews"); err != nil {
				t.Errorf("Incr() error = %v", err)
			}
		})
	}
	wg.Wait()

	got, err := store.Get("pageviews")
	if want := strconv.Itoa(hits); err != nil || got != want {
		t.Errorf("Get() = %q, %v, want %q", got, err, want)
	}
}
