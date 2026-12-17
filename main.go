package main

import "fmt"

func main() {

	store := NewStore()
	store.Set("A", "John Doe")
	store.Set("B", "Ramesh Lalwani")
	store.Set("C", "John Dawnwalker")
	store.Set("D", "Michael Scarn")

	fmt.Println(store)
}
