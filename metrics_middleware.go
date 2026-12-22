package main

import (
	. "github.com/Shriom-Trivedi/bigredis/store"
)

// =================================================================================================================================
// Metrics middleware tracks usage stats for the store.
// Like logging middleware, it wraps a Storer (the decorator pattern) and records how many times each operation gets called.
// =================================================================================================================================

type MetricsMiddleware struct {
	inner Storer // Any type of store (plain, ttl)

	getCalls    int
	setCalls    int
	deleteCalls int
	lenCalls    int
}

func NewMetricsMiddleware(inner Storer) *MetricsMiddleware {
	return &MetricsMiddleware{
		inner: inner,
	}
}
