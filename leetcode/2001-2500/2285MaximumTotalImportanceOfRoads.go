package leetcode

import "sort"

func maximumImportance(n int, roads [][]int) int64 {
	ans := int64(0)

	// 检查入读和出度
	in := make([]int, n)
	for _, r := range roads {
		in[r[0]]++
		in[r[1]]++
	}
	sort.Ints(in)
	for rank, degree := range in {
		ans += int64(rank+1) * int64(degree)
	}
	return ans
}
