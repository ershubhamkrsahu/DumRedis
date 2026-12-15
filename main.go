package main

import "fmt"

func main() {
	s := NewStore()

	s.Set("a", "42")
	s.Set("b", "72")

	value, _ := s.Get("a")
	fmt.Println(value)

	fmt.Println("DumGoKV - Go Key value store project")
}
