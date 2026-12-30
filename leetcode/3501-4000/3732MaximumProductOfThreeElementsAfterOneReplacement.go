package leetcode

import "slices"

func maxProduct3732(nums []int) int64 {
	n := len(nums)
	i64n := make([]int64, n)
	for i := range nums {
		i64n[i] = int64(nums[i])
	}
	slices.Sort(i64n)
	if i64n[0] >= 0 {
		return i64n[n-1] * i64n[n-2] * max(i64n[n-3], 100000)
	}

	if i64n[n-1] < 0 {
		return i64n[0] * i64n[1] * 100000
	}

	a := i64n[0] * i64n[1]
	if a < 0 {
		a = -a
	}
	b := i64n[n-1] * i64n[n-2]
	if b < 0 {
		b = -b
	}
	c := i64n[0] * i64n[n-1]
	if c < 0 {
		c = -c
	}
	return max(a, b, c) * 100000
}
