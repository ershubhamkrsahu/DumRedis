package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore(5)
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

func TestKeys_EmptyStore(t *testing.T) {
	store := NewStore(5)
	got := store.Keys()

	if len(got) != 0 {
		t.Errorf("Keys() on empty store = %v, want empty slice", got)
	}
}

func TestSetGet_EmptyKeys(t *testing.T) {
	store := NewStore(5)

	if _, err := store.Get(""); err == nil || !errors.Is(err, ErrEmptyKey) {
		t.Error("Get() failed")
	}
}

func TestSetGet_RoundTrip(t *testing.T) {
	store := NewStore(5)

	store.Set("hello", "world")

	if value, err := store.Get("hello"); err != nil || value != "world" {
		t.Error("Get() failed")
	}
	if value, err := store.Get("missing"); err == nil || value != "" {
		t.Error("Get() failed")
	}
}

func TestSet_ExceedCapacity(t *testing.T) {
	store := NewStore(2)

	if err := store.Set("a", "1"); err != nil {
		t.Error("Get() failed")
	}

	if err := store.Set("b", "2"); err != nil {
		t.Error("Get() failed")
	}

	if err := store.Set("b", "4"); err != nil {
		t.Error("Get() failed")
	}

	if err := store.Set("c", "2"); !errors.Is(err, ErrCapExceeded) {
		t.Error("Get() failed")
	}
}

// Table driven tests
func TestDelete(t *testing.T) {
	tests := []struct {
		name      string
		setup     map[string]string
		deleteKey string
		wantLen   int
	}{
		{"deletes existing key", map[string]string{"a": "1", "b": "2"}, "a", 1},
		{"no-op on missing key", map[string]string{"a": "1"}, "x", 1},
		{"no-op on empty store", map[string]string{}, "x", 0},
		{"deletes last remaining key", map[string]string{"only": "value"}, "only", 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore(5)
			for k, v := range tc.setup {
				store.Set(k, v)
			}

			store.Delete(tc.deleteKey)

			if got := store.Len(); got != tc.wantLen {
				t.Errorf("after Delete(%q): Len() = %d, want %d", tc.deleteKey, got, tc.wantLen)
			}

			if _, err := store.Get(tc.deleteKey); err == nil {
				t.Errorf("after Delete(%q): key still present", tc.deleteKey)
			}

		})
	}
}
