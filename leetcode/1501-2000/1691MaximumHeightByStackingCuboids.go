package leetcode

import (
	"slices"
	"sort"
)

func maxHeight(cuboids [][]int) int {
	for i := range cuboids {
		sort.Ints(cuboids[i])
	}
	sort.Slice(cuboids, func(i, j int) bool {
		aw, al, ah := cuboids[i][0], cuboids[i][1], cuboids[i][2]
		bw, bl, bh := cuboids[j][0], cuboids[j][1], cuboids[j][2]
		if aw == bw {
			if al == bl {
				return ah < bh
			}
			return al < bl
		}
		return aw < bw
	})

	n := len(cuboids)
	dp := make([]int, n)
	// 自己就是最牛逼的
	for i := range n {
		dp[i] = cuboids[i][2]
	}

	for i := 1; i < n; i++ {
		for j := i - 1; j >= 0; j-- {
			if cuboids[j][0] <= cuboids[i][0] && cuboids[j][1] <= cuboids[i][1] && cuboids[j][2] <= cuboids[i][2] {
				// 前面的可以落在这
				dp[i] = max(dp[i], dp[j]+cuboids[i][2])
			}
		}
	}
	return slices.Max(dp)
}
