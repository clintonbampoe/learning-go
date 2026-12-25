package main

import "fmt"

func main() {
	vals := []int{1, 2, 3}
	updateSlice(vals)
	fmt.Println(vals)
}

// if a slice is modified by a func the main slice only gets to
// see it's original slice (impl. by pointer to array, len, capacity)
func updateSlice(v []int) {
	v = append(v, 4, 5)
	fmt.Println(v)
}
