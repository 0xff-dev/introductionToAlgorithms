package leetcode

import "math/bits"

func maxProfit3530(n int, edges [][]int, score []int) int {
	pre := make([]int, n)
	for _, e := range edges {
		pre[e[1]] |= 1 << e[0]
	}

	f := make([]int, 1<<n)
	for i := range f {
		f[i] = -1
	}
	f[0] = 0
	for s := 0; s < (1 << n); s++ {
		if f[s] == -1 {
			continue
		}
		pos := bits.OnesCount(uint(s)) + 1
		for v := 0; v < n; v++ {
			if ((s>>v)&1) == 1 || (s&pre[v]) != pre[v] {
				continue
			}
			t := s | (1 << v)
			if f[s]+pos*score[v] > f[t] {
				f[t] = f[s] + pos*score[v]
			}
		}
	}
	return f[(1<<n)-1]
}
