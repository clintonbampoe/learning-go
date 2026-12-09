// Package functions contains impl. for the types of functions in Go.
package functions

import (
	"errors"
	"fmt"
)

// Div shows the base impl of a function
func Div(numerator, denominator float64) int {
	if denominator == 0 {
		return 0
	}

	result := numerator / denominator
	fmt.Println("Division result: ", result)
	return int(result)
}

// DivAndRemainder shows impl of functions with multiple return values
// And also returning the "error" value. Note that error is always the last value
// in a function of multiple return values.
func DivAndRemainder(numerator, denominator int) (int, int, error) {
	if denominator == 0 {
		return 0, 0, errors.New("cannot divide by zero")
	}

	return numerator / denominator, numerator % denominator, nil
}

// DivAndRemainderNamed shows impl of a function with named multiple return values
func DivAndRemainderNamed(numerator, denominator int) (result int, remainder int, err error) {
	if denominator == 0 {
		err = errors.New("cannot divide by zero")
		return result, remainder, err
	}

	result, remainder = numerator/denominator, numerator%denominator
	return result, remainder, err
}
