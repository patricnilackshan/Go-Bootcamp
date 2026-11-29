package main

import (
	"fmt"
)

func main() {
	// The size of an array must be stated; without it the type is a slice.

	// Declare an array and assign values later
	var num [3]int
	num[0] = 0
	num[1] = 1
	num[2] = 2
	fmt.Println(num)

	// Declare and assign in one step
	var num2 = [3]int{1, 2, 3}
	fmt.Println(num2)
	fmt.Println(len(num2))
}
