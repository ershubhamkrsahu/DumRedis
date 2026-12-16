package store

import "errors"

var ErrEmptyKey = errors.New("key is mandatory!")
var ErrStoreFull = errors.New("store is full!")
var ErrKeyNotExists = errors.New("key does not exists!")

type Storer interface {
	Get(key string) (string, error)
	Set(key, value string) error
	// Keys() []string
	Delete(key string)
	Len() int
}
