package main

import (
	"dumredis/store"
	"dumredis/store/kv"
	"encoding/base64"
	"fmt"
)

func main() {
	main_store := CreateStore()
	encrypted, err := SetKeyWithEncryption(main_store, "a", "hey you can see me")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(encrypted)
	main_store.Report()
}

func CreateStore() *MetricsMiddleware {
	keyValueStore := kv.NewStore(20)
	logger := NewLoggingMiddleware(keyValueStore)
	metrics := NewMetricsMiddleware(logger)
	return metrics
}

func SetKeyWithEncryption(store store.Storer, key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	if err := store.Set(key, encoded); err != nil {
		return "", err
	}

	store.Len()
	store.Get("key")

	return store.Get(key)
}
