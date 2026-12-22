package main

import (
	"encoding/base64"
	"fmt"

	. "github.com/Shriom-Trivedi/bigredis/store"
	"github.com/Shriom-Trivedi/bigredis/store/kv"
)

func main() {

	s := CreateStore()

	encrypted, err := SetKeyWithEncryption(s, "a", "Hello world with encryption.")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(encrypted)
}

func CreateStore() Storer {
	st := kv.NewStore(20)
	logger := NewLoggingMiddleware(st)
	return logger
}

func SetKeyWithEncryption(store Storer, key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	if err := store.Set(key, encoded); err != nil {
		return "", err
	}
	return store.Get(key)
}
