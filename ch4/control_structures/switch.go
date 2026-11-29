package controlstructures

import (
	"fmt"
)

// BaseSwitch defines the impl for a switch statement in Go
func BaseSwitch() {
	words := []string{
		"a", "cow", "smile", "gopher", "octopus", "anthropologist",
	}

	for _, word := range words {
		switch size := len(word); size {
		case 1, 2, 3, 4:
			fmt.Println(word, "is a short word")
		case 5:
			wordLen := size
			fmt.Println(word, "is exactly the right length", wordLen)
		case 6, 7, 8, 9:
		default:
			fmt.Println(word, "is a long word")
		}
	}
}

// SwitchAndLabel shows a snippet that uses switch statements and labels
func SwitchAndLabel() {
loop:
	for i := range 10 {
		switch {
		case i%2 == 0:
			fmt.Println(i, "is even")
		case i%3 == 0:
			fmt.Println(i, "is divisible by 3 but not 2")
		case i%7 == 0:
			fmt.Println("exit the loop!")
			break loop
		default:
			fmt.Println(i, "is boring")
		}
	}
}

// BlankSwitch defines an impl for using blank switches in Go. In this case,
// you can write a switch statement that does not specify the value you're
// switching against, and this allows you to use any boolean comparison for
// each case.
func BlankSwitch() {
	words := []string{"hi", "salutations", "hello"}
	for _, word := range words {
		switch wordLen := len(word); {
		case wordLen < 5:
			fmt.Println(word, "is a short word")
		case wordLen > 10:
			fmt.Println(word, "is a long word")
		default:
			fmt.Println(word, "is exactly the right length")
		}
	}
}
