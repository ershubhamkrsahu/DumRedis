package main

import (
	"fmt"
)

func main() {
	s := NewStore(2)

	err := s.Set("a", "42")
	if err != nil {
		fmt.Println(err)
	}

	err1 := s.Set("b", "72")
	if err1 != nil {
		fmt.Println(err1)
	}

	// s.Delete("a")

	if err := s.Set("c", "2"); err != nil {
		fmt.Println(err)
	}

	value, err := s.Get("b")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(value)

	fmt.Println("DumGoKV - Go Key value store project")
}
