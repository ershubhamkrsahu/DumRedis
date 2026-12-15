package main

import (
	"fmt"
	"maps"
	"slices"
)

type Store struct {
	data map[string]string
}

func (s *Store) Keys() []string {
	// keys := make([]string, 0, len(s.data))

	// for k := range s.data {
	// 	keys = append(keys, k)
	// }
	keys := slices.Collect(maps.Keys(s.data))

	// sort.Strings(keys)
	slices.Sort(keys)

	return keys
}

func (s *Store) Get(key string) (string, bool) {
	value, exists := s.data[key]
	return value, exists
}

func (s *Store) Set(key, value string) {
	s.data[key] = value
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func main() {
	s := NewStore()

	s.Set("a", "42")
	s.Set("b", "72")

	value, _ := s.Get("a")
	fmt.Println(value)

	fmt.Println("DumGoKV - Go Key value store project")
}
