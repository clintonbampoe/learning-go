// Package structures contains the impl. for diff types of structs in Go
package structures

import "fmt"

// BaseImpl defines base impl for a struct
func BaseImpl() {
	type person struct {
		name string
		age  int
	}
	bob := person{"Bob", 30}
	fmt.Println("Named struct: ", bob)
}
