package blocks

import "fmt"

// SingleShadow contains code snippet showing impl of single variable block
// shadowing
func SingleShadow() {
	x := 10
	if x > 5 {
		fmt.Println(x)
		x := 5
		fmt.Println(x)
	}

	fmt.Println(x)
}

// MultipleShadow contains snippet showing impl of multiple variable block
// shadows
func MultipleShadow() {
	x := 10
	if x > 5 {
		fmt.Println(x)
		x, y := 5, 20
		fmt.Println(x, y)
	}
	fmt.Println(x)
}
