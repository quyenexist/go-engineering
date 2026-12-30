package main

import "fmt"

type wallet struct {
	entries []int64
}

func main() {
	original := wallet{entries: []int64{100}}
	copied := original
	copied.entries[0] -= 30
	fmt.Println(original.entries[0])
}
