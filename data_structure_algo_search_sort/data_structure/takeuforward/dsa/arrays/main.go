package main

import "fmt"

func declare() {
	// 1. Zero-valued array: [0, 0, 0]
	var nums [3]int

	// 2. Array literal
	colors := [3]string{"red", "green", "blue"}

	// 3. Compiler infers length with "..."
	primes := [...]int{2, 3, 5, 7, 11}

	// 4. Sparse initialization by index
	sparse := [5]int{1: 10, 4: 40} // [0, 10, 0, 0, 40]

	fmt.Println(nums, colors, primes, sparse)
}

func larget_element_in_array(arr []int) int {
	largest := 0
	for i := 0; i < len(arr); i++ {
		if arr[i] > largest {
			largest = arr[i]
		}
	}
	return largest
}

func main() {
	declare()
	arr := [...]int{1, 2, 13, 6, 7, 8, 4, 6}
	large := larget_element_in_array(arr[:])
	fmt.Println("Largest Number is", large)
}
