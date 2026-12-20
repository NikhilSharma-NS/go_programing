package kth_largest_element_in_an_array

import "slices"

func FindKthLargest(nums []int, k int) int {

	slices.Sort(nums) // ascending: [1 3 5 9]

	return nums[len(nums)-k]
}
