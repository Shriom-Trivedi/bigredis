package middleware

import (
	"log"
	"os"

	"github.com/Shriom-Trivedi/bigredis/store"
)

type LoggingModdleware struct {
	inner  store.Storer // any Storer - the thing we are decorating
	logger *log.Logger
}

func NewLoggingMiddleware(inner store.Storer) *LoggingModdleware {
	return &LoggingModdleware{
		inner:  inner,
		logger: log.New(os.Stdout, "[log]", log.Ltime|log.Lmicroseconds),
	}
}

func (l *LoggingModdleware) Get(key string) (string, error) {
	l.logger.Printf("GET %q", key)

	val, err := l.inner.Get(key)

	if err != nil {
		l.logger.Printf("GET %q -> MISS (%v)", key, err)
	} else {
		l.logger.Printf("GET %q -> HIT", key)
	}

	return val, err
}

func (l *LoggingModdleware) Set(key, value string) error {
	l.logger.Printf("SET %q", key) // side effect
	return l.inner.Set(key, value)
}

func (l *LoggingModdleware) Delete(key string) {
	l.logger.Printf("DELETE %q", key)
	l.inner.Delete(key)
}

func (l *LoggingModdleware) Len() int {
	len := l.inner.Len()
	l.logger.Printf("LEN %q", len)
	return len
}

func (l *LoggingModdleware) Keys() []string {
	keys := l.inner.Keys()
	l.logger.Printf("KEYS %v", keys)
	return keys
}
