package controlstructures

import "fmt"

// BaseFor defines the complete C-style impl of a for loop
func BaseFor() {
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}
}

// ConditionOnlyFor defines a looping structure that allows you to leave off
// both the initialization and the increment statement. That gives a for statement
// that functions like a WHILE statement in other languages
func ConditionOnlyFor() {
	i := 1
	for i < 100 {
		fmt.Println(i)
	}
}

// InfiniteFor defines a looping structure that loops forever. It has no
// init, condition nor increment, it just loops until manually terminated.
func InfiniteFor() {
	for {
		fmt.Println("Hello")
	}
}

// ForRange defines a looping structure for iterating over elements
// in some of Go's built in types. FOR RANGE returns two values, first is the
// position/index in the data structure being iterated, and second is the value
// at that position. You can chose to discard any of the values when iterating
// over a data structure using the discard operator
func ForRange() {
	for i := range 10 {
		fmt.Println(i)
	}
}

// ForRangeSlice contains an impl for a for range iterating over a slice.
func ForRangeSlice() {
	evenValues := []int{2, 4, 6, 8, 10}

	for i, v := range evenValues {
		fmt.Println(i, v)
	}
}

// ForRangeMap contains an impl for a for range iterating over a map
func ForRangeMap() {
	m := map[string]int{
		"a": 1,
		"b": 2,
		"c": 3,
	}

	for i := range 3 {
		fmt.Println("Loop: ", i)
		for i, v := range m {
			fmt.Println(i, v)
		}
	}
}

// ForRangeString contains an impl for a FOR RANGE iterating over a string.
// This iterates over RUNES instead of BYTES and automatically handles the case
// where a single rune might be greater than one byte. If the loop encounters
// a byte that does not represent a valid UTF-8 value, the Unicode "Replacement
// Character" (hex value 0xfffd) is returned instead
func ForRangeString() {
	samples := []string{"hello", "apple_π!"}

	for _, sample := range samples {
		for i, v := range sample {
			fmt.Println(i, v, string(v))
		}
		fmt.Println()
	}
}

// ForRangeCopy shows an impl that explains that in iterating over a compound
// type (slice, map, array, etc), FOR RANGE copies the value from the compound
// type into the value variable. Modifying the value variable WOULD NOT change
// the value in the compound type
func ForRangeCopy() {
	samp := []int{1, 2, 3, 4, 5}

	for _, v := range samp {
		v *= 2
		fmt.Print(v, " ")
	}
	fmt.Println(samp)
}

// ForRangeLabelled defines impl on how to label FOR statements and traverse
// them idiomatically
func ForRangeLabelled() {
	samples := []string{"hello", "apple_π!"}

outer:
	for _, sample := range samples {
		for i, v := range sample {
			fmt.Println(i, v, string(v))

			if v == 'l' {
				continue outer
			}
		}
		fmt.Println()
	}
}
