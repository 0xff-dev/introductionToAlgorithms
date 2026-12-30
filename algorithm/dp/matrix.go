package dp

// A[i] 的尺寸是 dimensions[i] × dimensions[i+1]。
func MatrixChainCost(dimensions []int) int {
	if len(dimensions) <= 2 {
		return 0
	}

	count := len(dimensions) - 1
	cost := make([][]int, count)
	for i := range cost {
		cost[i] = make([]int, count)
	}

	for length := 2; length <= count; length++ {
		for left := 0; left+length <= count; left++ {
			right := left + length - 1
			for split := left; split < right; split++ {
				candidate := cost[left][split] + cost[split+1][right] +
					dimensions[left]*dimensions[split+1]*dimensions[right+1]
				if split == left || candidate < cost[left][right] {
					cost[left][right] = candidate
				}
			}
		}
	}
	return cost[0][count-1]
}
