package main

import (
	"errors"
	"maps"
	"slices"
)

var ErrEmptyKey = errors.New("empty key error!")
var ErrKeyNotExists = errors.New("key does not exists!")
var ErrCapExceeded = errors.New("max capacity reached!")

type Store struct {
	data   map[string]string
	maxCap int
}

func NewStore(maxCap int) *Store {
	return &Store{
		data:   make(map[string]string),
		maxCap: maxCap,
	}
}

func (s *Store) Keys() []string {
	keys := slices.Collect(maps.Keys(s.data))
	slices.Sort(keys)
	return keys
}

func (s *Store) Get(key string) (string, error) {
	if key == "" {
		return "", ErrEmptyKey
	}

	value, exists := s.data[key]
	if !exists {
		return "", ErrKeyNotExists
	}
	return value, nil
}

func (s *Store) Set(key, value string) error {
	_, err := s.Get(key)
	if errors.Is(err, ErrEmptyKey) {
		return ErrEmptyKey
	}
	if errors.Is(err, ErrKeyNotExists) && len(s.data) >= s.maxCap {
		return ErrCapExceeded
	}
	s.data[key] = value
	return nil
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func (s *Store) Len() int {
	return len(s.data)
}
