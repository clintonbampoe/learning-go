package structures

import "fmt"

// Anonymous defines an impl for an anonymous struct
func Anonymous() {
	pet := struct {
		name string
		kind string
	}{
		name: "Fido",
		kind: "dog",
	}

	fmt.Println("anonymous structs: ", pet)
}
