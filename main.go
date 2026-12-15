package main

import (
	"fmt"
)

func main() {
	s := NewStore()

	s.Set("a", "42")
	s.Set("b", "72")

	s.Delete("a")

	value, err := s.Get("a")

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(value)

	fmt.Println("DumGoKV - Go Key value store project")
}
