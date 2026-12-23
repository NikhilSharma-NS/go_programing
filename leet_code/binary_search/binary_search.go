package binary_search

func Search(nums []int, target int) int {

	for i := 0; i < len(nums); i++ {
		if nums[i] == target {
			return i
		}
	}
	return -1

}

func Binary_Search(nums []int, target int) int {

	for l, r := 0, len(nums)-1; l <= r; {
		mid := (l + r) / 2

		if nums[mid] > target {
			r = mid - 1
		} else if nums[mid] < target {
			l = mid + 1
		} else {
			return mid
		}
	}
	return -1

}
