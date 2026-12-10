package binarysearch

import "testing"

func TestHidden(t *testing.T) {
	largeArr := make([]int, 100000)
	for i := range largeArr {
		largeArr[i] = i*2 - 100000
	}

	cases := []struct {
		nums   []int
		target int
		want   int
	}{
		{[]int{-1, 0, 3, 5, 9, 12}, 2, -1},
		{[]int{1, 3, 5, 7, 9}, 1, 0},
		{[]int{1, 3, 5, 7, 9}, 9, 4},
		{[]int{-10, -5, 0}, -5, 1},
		{[]int{5}, 5, 0},
		{[]int{5}, -5, -1},
		{[]int{-1000000000, 1000000000}, 1000000000, 1},
		{largeArr, 99998, 99999},
		{largeArr, 1, -1},
		{nil, 1, -1},
	}
	for i, c := range cases {
		res := BinarySearch(c.nums, c.target)
		if res != c.want {
			t.Errorf("case %d: got %d, want %d", i, res, c.want)
		}
	}
}
