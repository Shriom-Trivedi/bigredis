package middleware

import (
	"fmt"
	"time"

	. "github.com/Shriom-Trivedi/bigredis/store"
)

// =================================================================================================================================
// Metrics middleware tracks usage stats for the store.
// Like logging middleware, it wraps a Storer (the decorator pattern) and records how many times each operation gets called.
// =================================================================================================================================

var _ Storer = (*MetricsMiddleware)(nil)

type MetricsMiddleware struct {
	inner Storer // Any type of store (plain, ttl)

	getCalls    int
	setCalls    int
	deleteCalls int
	lenCalls    int
	incrCalls   int

	getMisses       int
	totalGetLatency time.Duration
	totalSetLatency time.Duration
}

func NewMetricsMiddleware(inner Storer) *MetricsMiddleware {
	return &MetricsMiddleware{
		inner: inner,
	}
}

func (m *MetricsMiddleware) Get(key string) (string, error) {
	start := time.Now()

	val, err := m.inner.Get(key)

	if err != nil {
		m.getMisses++
	}

	m.getCalls++

	m.totalGetLatency += time.Since(start)

	return val, err
}

func (m *MetricsMiddleware) Set(key, value string) error {

	start := time.Now()

	err := m.inner.Set(key, value)
	m.setCalls++

	m.totalSetLatency += time.Since(start)

	return err
}

func (m *MetricsMiddleware) Delete(key string) {
	m.deleteCalls++
	m.inner.Delete(key)
}

func (m *MetricsMiddleware) Len() int {
	len := m.inner.Len()
	m.lenCalls++
	return len
}

func (m *MetricsMiddleware) Keys() []string {
	return m.inner.Keys()
}

func (m *MetricsMiddleware) Incr(key string) (int, error) {
	m.incrCalls++
	return m.inner.Incr(key)
}

func (m *MetricsMiddleware) Report() {
	fmt.Printf("GET calls: %d. (missed %d)\n", m.getCalls, m.getMisses)
	fmt.Printf("GET calls: %d.\n", m.setCalls)
	fmt.Printf("DEL calls: %d.\n", m.deleteCalls)
	fmt.Printf("LEN calls: %d.\n", m.lenCalls)
	fmt.Printf("INCR calls: %d.\n", m.incrCalls)

	if m.getCalls > 0 {
		avg := m.totalGetLatency / time.Duration(m.getCalls)
		fmt.Printf("Avg GET latency: %v.\n", avg)
	}

	if m.setCalls > 0 {
		avg := m.totalSetLatency / time.Duration(m.setCalls)
		fmt.Printf("Avg SET latency: %v\n", avg)
	}
}
