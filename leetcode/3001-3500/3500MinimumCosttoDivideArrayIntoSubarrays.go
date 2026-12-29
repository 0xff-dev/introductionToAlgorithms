package leetcode

const inf3500 int64 = 1 << 60

/*
// 三层不行
func minimumCost(nums []int, cost []int, k int) int64 {

	n := len(nums)
	p1, p2 := make([]int64, n+1), make([]int64, n+1)
	for i := range n {
		p1[i+1] = p1[i] + int64(nums[i])
		p2[i+1] = p2[i] + int64(cost[i])
	}

	// dp[i][r], 将前r个元素分成i个的最小驾驶
	dp := make([][]int64, n+1)
	for i := range n + 1 {
		dp[i] = make([]int64, n+1)
		for j := range n + 1 {
			dp[i][j] = inf3500
		}
	}
	dp[0][0] = 0
	i64k := int64(k)
	var best int64

	for end := 1; end <= n; end++ {
		for sp := 1; sp <= end; sp++ {
			leftCost := p1[end] + i64k*int64(sp)
			best = inf3500
			for prev := sp; prev <= end; prev++ {
				// [prev, end] 最后一个字数组
				// 前面就需要组成sp-1的分段
				if dp[sp-1][prev-1] == inf3500 {
					continue
				}
				// p2[prev, ]
				rightCose := (p2[end] - p2[prev-1])
				best = min(best, leftCost*rightCose+dp[sp-1][prev-1])
			}
			dp[sp][end] = best

		}
	}
	best = inf3500
	for i := 1; i <= n; i++ {
		if dp[i][n] <= inf3500 {
			best = min(best, dp[i][n])
		}
	}
	return best
}
*/

func minimumCost(nums []int, cost []int, k int) int64 {
	n := len(nums)
	if n == 0 {
		return 0
	}

	p1 := make([]int64, n+1)
	p2 := make([]int64, n+1)
	for i := 0; i < n; i++ {
		p1[i+1] = p1[i] + int64(nums[i])
		p2[i+1] = p2[i] + int64(cost[i])
	}

	// dp[i] 表示将 nums[i..n-1] 划分为若干子数组的最小总代价
	dp := make([]int64, n+1)
	for i := 0; i < n; i++ {
		dp[i] = inf3500
	}
	dp[n] = 0

	k64 := int64(k)

	for i := n - 1; i >= 0; i-- {
		kSuffixCost := k64 * (p2[n] - p2[i])
		best := inf3500
		for j := i; j < n; j++ {
			curSegCost := p1[j+1] * (p2[j+1] - p2[i])
			total := curSegCost + kSuffixCost + dp[j+1]
			if total < best {
				best = total
			}
		}
		dp[i] = best
	}

	return dp[0]
}
