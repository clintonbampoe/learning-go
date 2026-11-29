package structures

import "fmt"

// Converting shows snippets where structs with same fields and same names
// can be converted to one another
func Converting() {
	type firstPerson struct {
		name string
		age  int
	}

	type secondPerson struct {
		name string
		age  int
	}

	a := firstPerson{"Bob", 40}
	b := secondPerson{"Susan", 35}

	// fmt.Println(a == b)
	// Compile time error, mismatched types

	// Convering a to secondPerson works because underlying struct definitions
	// match exactly
	c := secondPerson(a)

	// Can compare b and c since they're the same type
	fmt.Println("Comparing... ", b == c)

	d := struct {
		name string
		age  int
	}{
		"Bob",
		40,
	}

	// Can compare d and b even though d is anonymous, definitions match exactly
	fmt.Println("Comparing... ", c == d)
}
