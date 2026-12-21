package ttl

import (
	"fmt"
	"sort"
	"time"

	. "github.com/Shriom-Trivedi/bigredis/errorUtils"
)

// =====================================================================================================================================
// TTLSTORE(Time To Leave Store): This is an additional store method - a second engine that expires keys automatically
// =====================================================================================================================================
// TTLSTORE wraps a map but adds an expiry time to every value.
// Get returns ErrKeyNotFound for expired keys, exactly like a missing key.
// =====================================================================================================================================

type TTLStore struct {
	data map[string]ttlEntry
	ttl  time.Duration
}

type ttlEntry struct {
	value      string
	expriresAt time.Time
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

	t.data[key] = ttlEntry

	return nil
}

func (t *TTLStore) Get(key string) (string, error) {
	if key == "" {
		return "", ErrEmptyKey
	}

	entry, ok := t.data[key]

	if !ok || time.Now().After(entry.expriresAt) {
		// lazy eviction - no background job scanning for expired keys
		// deleted on demand
		delete(t.data, key)

		return "", fmt.Errorf("Key %s does not exists", key)
	}

	return entry.value, nil
}

// Keys returns every key in the store present currently. sorted alphabetically.
func (t *TTLStore) Keys() []string {
	keys := make([]string, 0, len(t.data))

	// sort them alphabetically
	for k := range t.data {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return keys
}

func (t *TTLStore) Delete(key string) { delete(t.data, key) }
func (t *TTLStore) Len() int          { return len(t.data) }
