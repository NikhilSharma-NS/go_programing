package main

import (
	"container/heap"
	"fmt"
	"math"
	"slices"
	"strconv"
)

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

func second_largest_element_in_array(arr []int) (int, int) {

	largest := math.MinInt
	second_largest := math.MinInt

	if len(arr) == 0 || len(arr) == 1 {
		if len(arr) == 0 {
			return largest, second_largest
		}
		return arr[0], arr[0]
	}

	for i := 0; i < len(arr); i++ {
		if largest < arr[i] {
			largest = arr[i]
		}
		fmt.Println("largest", largest)
	}

	for i := 0; i < len(arr); i++ {
		if second_largest < arr[i] && arr[i] != largest {
			second_largest = arr[i]
		}
		fmt.Println("second_largest ", second_largest)
	}
	return largest, second_largest
}

func second_largest_element_in_array_optimal(arr []int) (int, int) {
	largest := math.MinInt
	second_largest := math.MinInt

	if len(arr) == 0 || len(arr) == 1 {
		if len(arr) == 0 {
			return largest, second_largest
		}
		return arr[0], arr[0]
	}
	largest = arr[0]

	for i := 0; i < len(arr); i++ {
		if arr[i] > largest {
			second_largest = largest
			largest = arr[i]
		} else if arr[i] > second_largest && arr[i] != largest {
			second_largest = arr[i]
		}
		fmt.Println("largest:::", largest)

		fmt.Println("second_largest:::: ", second_largest)

	}
	return largest, second_largest
}

func second_smallest_element_in_array_optimal(arr []int) (int, int) {

	smallest := arr[0]
	secondsmallest := math.MaxInt
	fmt.Println("arch size", strconv.IntSize, "second largest", secondsmallest)

	for i := 0; i < arr[i]; i++ {
		if arr[i] < smallest {
			secondsmallest = smallest
			smallest = arr[i]
		} else if arr[i] < secondsmallest && arr[i] != smallest {
			secondsmallest = arr[i]
		}
	}

	return smallest, secondsmallest

}

func arrayIsSortedOrNot(arr []int) bool {

	for i := 1; i < len(arr); i++ {
		if arr[i] < arr[i-1] {
			return false
		}
	}
	return true
}

func kthLargestElement(arr []int, k int) int {

	slices.Sort(arr) // ascending: [1 3 5 9]

	return arr[len(arr)-k]

}

// kth largest using heap

type minHeap []int

func (h minHeap) Len() int { return len(h) }

func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }

func (h minHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	val := old[n-1]
	*h = old[:n-1]
	return val
}

func findKthLargestusingHeap(nums []int, k int) int {
	if k <= 0 || k > len(nums) {
		return 0 // or return (int, error) in production code
	}

	h := &minHeap{}
	heap.Init(h)

	for _, num := range nums {
		heap.Push(h, num)
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	return (*h)[0]
}

func removeDuplicteinSortedArray(nums []int) []int {

	i := 0

	for j := 1; j < len(nums); j++ {
		if nums[j] != nums[i] {
			i = i + 1
			nums[i] = nums[j]
		}
	}

	return nums[:i+1]
}

func main() {
	declare()
	arr := []int{1, 2, 13, 6, 7, 8, 4, 43}
	large := larget_element_in_array(arr)
	fmt.Println("Largest Number is", large)

	arr1 := []int{1, 2, 3, 9, 5, 6, 7, 23}

	largest, second_largest := second_largest_element_in_array(arr)
	fmt.Println("Largest Number and Second Largest ", largest, second_largest)
	fmt.Println("--------------------")

	largest1, secsecond_largest1 := second_largest_element_in_array_optimal(arr)
	fmt.Println("Laregst number and Second Largest", largest1, secsecond_largest1)

	smallest, s_smallest := second_smallest_element_in_array_optimal(arr)

	fmt.Println("Smallest number and Second Smallest", smallest, s_smallest)

	sort := arrayIsSortedOrNot(arr1)

	fmt.Println("sorted or not", sort)

	kth_lar := kthLargestElement(arr1, 3)

	fmt.Println(kth_lar)

	kth_larg_heap := findKthLargestusingHeap(arr1, 3)

	fmt.Println("kth_largest using heap", kth_larg_heap)

	arr_dupl := []int{1, 1, 2, 2, 2, 3, 3, 4, 5, 66, 67, 67}

	non_duplicatearray := removeDuplicteinSortedArray(arr_dupl)

	fmt.Println("Removed duplicare in sorted array", non_duplicatearray)

}
