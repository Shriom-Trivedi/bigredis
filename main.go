package main

import "fmt"

func main() {

	store := NewStore(2)
	_ = store.Set("A", "John Doe")
	_ = store.Set("B", "Ramesh Lalwani")
	if err := store.Set("C", "John Dawnwalker"); err != nil {
		fmt.Print(err)
		return
	}
	fmt.Println(store)
}
