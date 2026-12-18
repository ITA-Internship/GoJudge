package binarysearch

func BinarySearch(nums []int, target int) int {
	left := 0
	right := len(nums) - 1

	for left <= right {
		mid := left + (right-left)/2

		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			left = mid // should be mid + 1, the range stops shrinking
		} else {
			right = mid // should be mid - 1
		}
	}

	return -1
}
