package store

// interface for different store implementation.
type Storer interface {
	Get(key string) (string, error) // Also excepts Get(string) (string, error)
	Set(key, value string) error
	Delete(key string)
	Len() int
	Keys() []string
	Incr(string) (int, error)
}
