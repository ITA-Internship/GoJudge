package binarysearch

func BinarySearch(nums []int, target int) int {
	left := 0
	right := len(nums) // should be len(nums) - 1, reads past the end

	for left <= right {
		mid := left + (right-left)/2

		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}
