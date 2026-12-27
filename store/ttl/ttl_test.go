package ttl

import (
	"errors"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Shriom-Trivedi/bigredis/errorUtils"
)

func TestTTLStore_GetBeforeExpiry(t *testing.T) {
	s := NewTTLStore(1 * time.Second)
	_ = s.Set("k", "v")

	got, err := s.Get("k")
	if err != nil || got != "v" {
		t.Fatalf("expected v, got %q %v", got, err)
	}
}

func TestTTLStore_GetAfterExpiry(t *testing.T) {
	s := NewTTLStore(50 * time.Millisecond)
	_ = s.Set("k", "v")

	time.Sleep(100 * time.Millisecond)

	_, err := s.Get("k")
	if err == nil {
		t.Fatal("expected error after TTL, got nil")
	}
}

func TestTTLStore_ExpiredKeyEvicted(t *testing.T) {
	s := NewTTLStore(50 * time.Millisecond)
	_ = s.Set("k", "v")

	time.Sleep(100 * time.Millisecond)
	s.Get("k")
	// Len skips expired keys, so check the map itself to prove Get removed it.
	if len(s.data) != 0 {
		t.Fatalf("expected key to be evicted, but map still has %d entries", len(s.data))
	}
}

func TestTTLStore_GetReturnsErrKeyNotFound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewTTLStore(time.Second)
		_ = s.Set("expired", "v")
		time.Sleep(2 * time.Second)

		for _, key := range []string{"missing", "expired"} {
			if _, err := s.Get(key); !errors.Is(err, errorUtils.ErrKeyNotFound) {
				t.Errorf("Get(%q) error = %v, want ErrKeyNotFound", key, err)
			}
		}
	})
}

func TestTTLStore_LenAndKeysSkipExpired(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewTTLStore(10 * time.Second)
		_ = s.Set("old", "v")
		time.Sleep(6 * time.Second)
		_ = s.Set("new", "v")
		time.Sleep(6 * time.Second) // "old" has expired, "new" has not

		if got := s.Len(); got != 1 {
			t.Errorf("Len() = %d, want 1", got)
		}

		if got, want := s.Keys(), []string{"new"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Keys() = %v, want %v", got, want)
		}
	})
}

func TestTTLStore_Incr(t *testing.T) {
	s := NewTTLStore(time.Minute)

	for want := 1; want <= 3; want++ {
		if got, err := s.Incr("n"); err != nil || got != want {
			t.Fatalf("Incr() = %d, %v, want %d", got, err, want)
		}
	}

	if _, err := s.Incr(""); !errors.Is(err, errorUtils.ErrEmptyKey) {
		t.Errorf("Incr(\"\") error = %v, want ErrEmptyKey", err)
	}

	_ = s.Set("word", "abc")
	if _, err := s.Incr("word"); err == nil {
		t.Error("Incr() on a non-number: expected an error, got nil")
	}
}

func TestTTLStore_IncrKeepsExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewTTLStore(10 * time.Second)
		_ = s.Set("n", "5")

		time.Sleep(6 * time.Second)
		if got, err := s.Incr("n"); err != nil || got != 6 {
			t.Fatalf("Incr() = %d, %v, want 6", got, err)
		}

		// 12s after Set: the key must be gone even though Incr ran at 6s.
		time.Sleep(6 * time.Second)
		if _, err := s.Get("n"); !errors.Is(err, errorUtils.ErrKeyNotFound) {
			t.Errorf("Get() error = %v, want ErrKeyNotFound", err)
		}

		// Incr on an expired key starts again from 0 with a fresh TTL.
		if got, err := s.Incr("n"); err != nil || got != 1 {
			t.Fatalf("Incr() after expiry = %d, %v, want 1", got, err)
		}
		time.Sleep(6 * time.Second)
		if got, err := s.Get("n"); err != nil || got != "1" {
			t.Errorf("Get() = %q, %v, want \"1\"", got, err)
		}
	})
}

func TestTTLStore_IncrConcurrent(t *testing.T) {
	s := NewTTLStore(time.Minute)
	const hits = 5000

	var wg sync.WaitGroup
	for range hits {
		wg.Go(func() {
			if _, err := s.Incr("pageviews"); err != nil {
				t.Errorf("Incr() error = %v", err)
			}
		})
	}
	wg.Wait()

	got, err := s.Get("pageviews")
	if want := strconv.Itoa(hits); err != nil || got != want {
		t.Errorf("Get() = %q, %v, want %q", got, err, want)
	}
}
