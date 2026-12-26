package main

import (
	"encoding/base64"
	"fmt"
	"time"

	. "github.com/Shriom-Trivedi/bigredis/store"
	"github.com/Shriom-Trivedi/bigredis/store/kv"
	"github.com/Shriom-Trivedi/bigredis/store/ttl"

	"github.com/Shriom-Trivedi/bigredis/middleware"
)

func main() {
	cmds := []Command{
		{Op: "SET", Key: "env", Value: "production"},
		{Op: "SET", Key: "version", Value: "0.0.1"},
		{Op: "SET", Key: "debug", Value: "true"},
		{Op: "GET", Key: "env"},
		{Op: "SET", Key: "region", Value: "eu-west-1"},
		{Op: "GET", Key: "version"},
	}

	s := ttl.NewTTLStore(time.Second)
	RestoreOnBoot(s, cmds)

	fmt.Println("restored, store size:", s.Len())
	fmt.Println("keys:", s.Keys())
}

func PopulateDefaults(s Storer) error {
	defaults := map[string]string{
		"env":     "development",
		"version": "0.0.1",
		"debug":   "true",
	}

	for k, v := range defaults {
		if err := s.Set(k, v); err != nil {
			return fmt.Errorf("PopulateDefaults: %w", err)
		}
	}

	return nil
}

func CreateStore() Storer {
	st := kv.NewStore(20)
	logger := middleware.NewLoggingMiddleware(st)
	metrics := middleware.NewMetricsMiddleware(logger)
	return metrics
}

func SetKeyWithEncryption(store Storer, key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	if err := store.Set(key, encoded); err != nil {
		return "", err
	}
	return store.Get(key)
}
