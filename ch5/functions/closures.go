package functions

import (
	"fmt"
	"sort"
)

type Person struct {
	FirstName string
	LastName  string
	Age       int
}

// Closures shows snippet that impl closures.
// N.B. Go is call by values. (Whatever that means :[ )
func Closures() {
	people := []Person{
		{"Pat", "Patterson", 37},
		{"Tracy", "Bobbert", 23},
		{"Fred", "Fredson", 18},
	}
	fmt.Println(people)

	function := func(i int, j int) bool {
		return people[i].Age < people[j].Age
	}
	sort.Slice(people, function)
}

// MakeMult defines impl. that shows that you can return a closure as a return
// value to a function.
func MakeMult(base int) func(int) int {
	function := func(factor int) int {
		return factor * base
	}

	return function
}
