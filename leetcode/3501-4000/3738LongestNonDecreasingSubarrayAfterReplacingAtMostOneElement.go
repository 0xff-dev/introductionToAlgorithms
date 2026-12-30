package leetcode

import "slices"

func longestSubarray3738(nums []int) int {
	n := len(nums)
	l := make([]int, n)
	r := make([]int, n)

	l[0] = 1
	for i := 1; i < n; i++ {
		if nums[i] >= nums[i-1] {
			l[i] = l[i-1] + 1
			continue
		}
		l[i] = 1
	}
	r[n-1] = 1
	for i := n - 2; i >= 0; i-- {
		if nums[i] <= nums[i+1] {
			r[i] = r[i+1] + 1
			continue
		}
		r[i] = 1
	}

	ret := max(slices.Max(l), slices.Max(r))
	for i := range n {
		if i > 0 {
			ret = max(ret, l[i-1]+1)
		}
		if i < n-1 {
			ret = max(ret, r[i+1]+1)
		}
		if i > 0 && i < n-1 && nums[i-1] <= nums[i+1] {
			ret = max(ret, l[i-1]+r[i+1]+1)
		}
	}
	return ret
}
