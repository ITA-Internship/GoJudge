package binarysearch

func BinarySearch(nums []int, target int) int {
	for _, n := range nums {
		if n == target {
			return true // returns bool, the function returns int
		}
	}

	return false
}
