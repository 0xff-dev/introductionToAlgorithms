package leetcode

import "slices"

func longestArithmetic(nums []int) int {
	n := len(nums)
	l := make([]int, n)
	r := make([]int, n)
	// 最短就是2和前一个组合
	l[0] = 1
	l[1] = 2
	var c, diff int
	diff = nums[1] - nums[0]
	for i := 2; i < n; i++ {
		c = nums[i] - nums[i-1]
		if c == diff {
			l[i] = l[i-1] + 1
			continue
		}
		diff = c
		l[i] = 2
	}

	r[n-1] = 1
	r[n-2] = 2
	diff = nums[n-1] - nums[n-2]
	for i := n - 3; i >= 0; i-- {
		c = nums[i+1] - nums[i]
		if c == diff {
			r[i] = r[i+1] + 1
			continue
		}
		diff = c
		r[i] = 2
	}

	ret := slices.Max(l)
	for i := range n {
		ret = max(ret, l[i], r[i])
		if i > 0 {
			ret = max(ret, l[i-1]+1)
		}
		if i < n-1 {
			ret = max(ret, r[i+1]+1)
		}
		// 9, 7 5, 3, 1
		if i > 0 && i < n-1 && (nums[i+1]-nums[i-1])%2 == 0 {
			// 明确左右的步间距, 只有左右相等，才能拼接
			step := (nums[i+1] - nums[i-1]) / 2
			// 判断前后是否相等
			ll := 1
			if i >= 2 && nums[i-1]-nums[i-2] == step {
				ll = l[i-1]
			}

			rl := 1
			if i <= n-3 && nums[i+2]-nums[i+1] == step {
				rl = r[i+1]
			}
			ret = max(ret, ll+rl+1)
		}
	}
	return ret
}
