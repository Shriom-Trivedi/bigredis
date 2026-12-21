package main

import (
	"encoding/base64"
	"fmt"
	"time"

	. "github.com/Shriom-Trivedi/bigredis/store"
	"github.com/Shriom-Trivedi/bigredis/store/kv"
	"github.com/Shriom-Trivedi/bigredis/store/ttl"
)

func main() {

	KVStore := kv.NewStore(20)

	encrypted, err := SetKeyWithEncryption(KVStore, "a", "Hello world with encryption.")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(encrypted)

	// // TTL Store
	ttlStore := ttl.NewTTLStore(time.Second * 2)
	encryptedTtlValue, err := SetKeyWithEncryption(ttlStore, "a", "Hello world from TTL Store")
	if err != nil {
		fmt.Println(err)
		return
	}
	
	fmt.Println(encryptedTtlValue)
}

func SetKeyWithEncryption(store Storer, key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	if err := store.Set(key, encoded); err != nil {
		return "", err
	}
	return store.Get(key)
}
