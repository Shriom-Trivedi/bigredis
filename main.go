package main

import (
	"encoding/base64"
	"fmt"

	. "github.com/Shriom-Trivedi/bigredis/store"
	"github.com/Shriom-Trivedi/bigredis/store/kv"

	"github.com/Shriom-Trivedi/bigredis/middleware"
)

func main() {

	// s := CreateStore()

	st := kv.NewStore(20)
	logger := middleware.NewLoggingMiddleware(st)
	metrics := middleware.NewMetricsMiddleware(logger)

	encrypted, err := SetKeyWithEncryption(metrics, "a", "Hello world with encryption.")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(encrypted)
	metrics.Report()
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
