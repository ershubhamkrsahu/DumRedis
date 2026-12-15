package main

import (
	"reflect"
	"testing"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore()
	store.Set("delta", "4")
	store.Set("bravo", "2")
	store.Set("alpha", "1")
	store.Set("charlie", "3")

	got := store.Keys()
	want := []string{"alpha", "bravo", "charlie", "delta"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Keys() = %v, want %v", got, want)
	}
}
