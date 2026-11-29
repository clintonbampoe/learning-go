package controlstructures

import (
	"fmt"
	"math/rand"
)

// BaseIf contains the base impl for a regular if statement
func BaseIf() {
	n := rand.Intn(10)

	if n == 0 {
		fmt.Println("Thats too low")
	} else if n > 5 {
		fmt.Println("Thats too high")
	} else {
		fmt.Println("That's a good number")
	}
}

// ScopedIf contains the impl for scoping variables to if statements such that
// they are undefined outside those statements
func ScopedIf() {
	if n := rand.Intn(10); n == 0 {
		fmt.Println("Thats too low")
	} else if n > 5 {
		fmt.Println("Thats too high")
	} else {
		fmt.Println("That's a good number")
	}
}
