package functions

import "fmt"

// Anonymous defines impl for an anonymous function
func Anonymous() {
	for i := range 5 {
		func(j int) {
			fmt.Println("Printing: ", j, "from inside an anonymous function")
		}(i)
	}
}
