package middleware

import (
	"testing"
	"time"

	"github.com/Shriom-Trivedi/bigredis/store"
	"github.com/Shriom-Trivedi/bigredis/store/kv"
	"github.com/Shriom-Trivedi/bigredis/store/ttl"
)

// Both engines must work underneath metrics wrapping logging.
func TestMiddleware_StacksOverBothEngines(t *testing.T) {
	engines := map[string]store.Storer{
		"kv":  kv.NewStore(0),
		"ttl": ttl.NewTTLStore(time.Minute),
	}

	for name, engine := range engines {
		t.Run(name, func(t *testing.T) {
			m := NewMetricsMiddleware(NewLoggingMiddleware(engine))

			for want := 1; want <= 2; want++ {
				if got, err := m.Incr("n"); err != nil || got != want {
					t.Fatalf("Incr() = %d, %v, want %d", got, err, want)
				}
			}

			if got, err := engine.Get("n"); err != nil || got != "2" {
				t.Errorf("engine Get() = %q, %v, want \"2\"", got, err)
			}

			if m.incrCalls != 2 {
				t.Errorf("incrCalls = %d, want 2", m.incrCalls)
			}
		})
	}
}
