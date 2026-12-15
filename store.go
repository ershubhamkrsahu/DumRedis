package main

import (
	"fmt"
	"maps"
	"slices"
)

type Store struct {
	data map[string]string
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func (s *Store) Keys() []string {
	keys := slices.Collect(maps.Keys(s.data))
	slices.Sort(keys)
	return keys
}

func (s *Store) Get(key string) (string, error) {
	value, exists := s.data[key]
	if !exists {
		return "", fmt.Errorf("key '%s' does not exist", key)
	}
	return value, nil
}

func (s *Store) Set(key, value string) {
	s.data[key] = value
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func (s *Store) Len() int {
	return len(s.data)
}
