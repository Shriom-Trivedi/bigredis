package ttl

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	. "github.com/Shriom-Trivedi/bigredis/errorUtils"
	"github.com/Shriom-Trivedi/bigredis/store"
)

var _ store.Storer = (*TTLStore)(nil)

// =====================================================================================================================================
// TTLSTORE(Time To Leave Store): This is an additional store method - a second engine that expires keys automatically
// =====================================================================================================================================
// TTLSTORE wraps a map but adds an expiry time to every value.
// Get returns ErrKeyNotFound for expired keys, exactly like a missing key.
// =====================================================================================================================================

type TTLStore struct {
	// Plain Mutex, not RWMutex: Get can delete an expired key, so it writes too.
	mu   sync.Mutex
	data map[string]ttlEntry
	ttl  time.Duration
}

type ttlEntry struct {
	value      string
	expriresAt time.Time
}

func (e ttlEntry) expired(now time.Time) bool {
	return now.After(e.expriresAt)
}

func NewTTLStore(ttl time.Duration) *TTLStore {
	return &TTLStore{
		data: make(map[string]ttlEntry),
		ttl:  ttl,
	}
}

func (t *TTLStore) Set(key, value string) error {
	if key == "" {
		return ErrEmptyKey
	}

	ttlEntry := ttlEntry{
		value:      value,
		expriresAt: time.Now().Add(t.ttl),
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.data[key] = ttlEntry

	return nil
}

func (t *TTLStore) Get(key string) (string, error) {
	if key == "" {
		return "", ErrEmptyKey
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	entry, ok := t.data[key]

	if !ok || entry.expired(time.Now()) {
		// lazy eviction - no background job scanning for expired keys
		// deleted on demand
		delete(t.data, key)

		return "", fmt.Errorf("Get(%q): %w", key, ErrKeyNotFound)
	}

	return entry.value, nil
}

// Incr adds 1 to the number stored at key.
// An existing key keeps its current expiry (same as Redis).
// A missing or expired key starts from 0 with a fresh TTL.
func (t *TTLStore) Incr(key string) (int, error) {
	if key == "" {
		return 0, ErrEmptyKey
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	current := 0

	entry, ok := t.data[key]
	if ok && !entry.expired(now) {
		v, err := strconv.Atoi(entry.value)
		if err != nil {
			return 0, fmt.Errorf("INCR %q: %w", key, err)
		}

		current = v
	} else {
		entry.expriresAt = now.Add(t.ttl)
	}

	current++
	entry.value = strconv.Itoa(current)
	t.data[key] = entry

	return current, nil
}

// Keys returns every key that has not expired, sorted alphabetically.
func (t *TTLStore) Keys() []string {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	keys := make([]string, 0, len(t.data))

	// sort them alphabetically
	for k, entry := range t.data {
		if !entry.expired(now) {
			keys = append(keys, k)
		}
	}

	sort.Strings(keys)

	return keys
}

func (t *TTLStore) Delete(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	delete(t.data, key)
}

// Len returns the number of keys that have not expired.
func (t *TTLStore) Len() int {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	count := 0

	for _, entry := range t.data {
		if !entry.expired(now) {
			count++
		}
	}

	return count
}
