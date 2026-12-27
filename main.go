package main

import (
	"fmt"
	"log"

	"github.com/Shriom-Trivedi/bigredis/store/kv"
)

func main() {
	s := kv.NewStore(0)

	s.Set("pageviews", "0")

	const hits = 1000
	cmds := make([]Command, hits)
	for i := range cmds {
		cmds[i] = Command{
			Op:  "INCR",
			Key: "pageviews",
		}
	}

	if err := RestoreOnBoot(s, cmds); err != nil {
		log.Fatal(err)
	}

	got, _ := s.Get("pageviews")
	fmt.Printf("expected: %d\n", hits)
	fmt.Printf("got:	  %s\n", got)
}

// func PopulateDefaults(s Storer) error {
// 	defaults := map[string]string{
// 		"env":     "development",
// 		"version": "0.0.1",
// 		"debug":   "true",
// 	}

// 	for k, v := range defaults {
// 		if err := s.Set(k, v); err != nil {
// 			return fmt.Errorf("PopulateDefaults: %w", err)
// 		}
// 	}

// 	return nil
// }

// func CreateStore() Storer {
// 	st := kv.NewStore(20)
// 	logger := middleware.NewLoggingMiddleware(st)
// 	metrics := middleware.NewMetricsMiddleware(logger)
// 	return metrics
// }

// func SetKeyWithEncryption(store Storer, key, val string) (string, error) {
// 	encoded := base64.StdEncoding.EncodeToString([]byte(val))
// 	if err := store.Set(key, encoded); err != nil {
// 		return "", err
// 	}
// 	return store.Get(key)
// }
