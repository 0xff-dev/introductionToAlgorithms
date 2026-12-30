package leetcode

import "sort"

func minimumDifference1984(nums []int, k int) int {
	if k == 1 {
		return 0
	}

	sort.Ints(nums)
	ret := nums[k-1] - nums[0]

	for i := 1; i+k <= len(nums); i++ {
		ret = min(ret, nums[i+k-1]-nums[i])
	}
	return ret
}
