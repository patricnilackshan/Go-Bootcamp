package main

import (
	"fmt"
	"sort"
)

func main() {
	// A slice is an abstraction over arrays. When an append exceeds the
	// capacity, Go allocates a new backing array with larger capacity.
	var things = []string{"maleta", "ropa", "reloj"}
	fmt.Println(len(things))
	fmt.Println(cap(things))
	things = append(things, "bolso")
	fmt.Println(things)
	fmt.Println(len(things))
	fmt.Println(cap(things))
	things = things[2:3] // re-slice: keep only the third element
	fmt.Println(things)

	// Create a slice with make(type, length, capacity)
	made := make([]int, 5, 10)
	fmt.Println(made)

	// Create a slice from an array
	arr := [6]int{1, 2, 3, 4, 5, 6}
	fmt.Println(arr)
	fmt.Println(arr[1:3])

	// Sort integers and check whether a slice is sorted
	nums := []int{4, 3, 2, 1}
	sort.Ints(nums)
	fmt.Println(nums)
	fmt.Println(sort.IntsAreSorted(nums))
}
