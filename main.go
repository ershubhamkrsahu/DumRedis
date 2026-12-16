package main

import (
	"dumredis/store"
	"dumredis/store/kv"
	"dumredis/store/ttl"
	"encoding/base64"
	"fmt"
	"time"
)

func main() {
	keyValueStore := kv.NewStore(20)
	encrypted, err := SetKeyWithEncryption(keyValueStore, "a", "hey you can see me")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(encrypted)

	ttlStore := ttl.NewTTLStore(2 * time.Second)
	encryptedTTLValue, err := SetKeyWithEncryption(ttlStore, "b", "a ttl encrypted message")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(encryptedTTLValue)
	fmt.Println("DumGoKV - Go Key value store project")
}

func SetKeyWithEncryption(store store.Storer, key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	if err := store.Set(key, encoded); err != nil {
		return "", err
	}
	return store.Get(key)
}
