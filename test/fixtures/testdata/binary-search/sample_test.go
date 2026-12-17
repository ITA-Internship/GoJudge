package binarysearch

import "testing"

func TestSample(t *testing.T) {
	res := BinarySearch([]int{-1, 0, 3, 5, 9, 12}, 9)
	if res != 4 {
		t.Errorf("BinarySearch([-1 0 3 5 9 12], 9) = %d, want 4", res)
	}
}
