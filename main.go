package main

import (
	"encoding/base64"
	"fmt"
)

func main() {
	keyValueStore := NewStore(20)
	encrypted, err := SetKeyWithEncryption(*keyValueStore, "a", "hey you can see me")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(encrypted)

	// ttlStore := NewTTLStore(2 * time.Second)
	// encryptedTTLValue, err := SetKeyWithEncryption(*ttlStore, "a", "hey you can see me")
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// fmt.Println(encryptedTTLValue)

	fmt.Println("DumGoKV - Go Key value store project")
}

func SetKeyWithEncryption(store Store, key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	if err := store.Set(key, encoded); err != nil {
		return "", err
	}
	return store.Get(key)
}
