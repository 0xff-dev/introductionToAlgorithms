package leetcode

func kthSmallest1439(mat [][]int, k int) int {
	l, r := 0, 0
	m, n := len(mat), len(mat[0])
	for i := range m {
		r += mat[i][n-1]
		l += mat[i][0]
	}
	r++

	minAfter := make([]int, m+1)
	for i := m - 1; i >= 0; i-- {
		minAfter[i] = minAfter[i+1] + mat[i][0]
	}
	var dfs func(row, sum, mid int) int
	dfs = func(row, sum, mid int) int {
		if row >= m {
			return 1
		}
		if sum+minAfter[row] > mid {
			return 0
		}
		cnt := 0
		for col := range n {
			next := sum + mat[row][col]
			if next > mid || next+minAfter[row+1] > mid {
				break
			}
			cnt += dfs(row+1, next, mid)
			if cnt >= k {
				break
			}
		}

		return cnt
	}

	for l < r {
		mid := l + (r-l)/2
		if dfs(0, 0, mid) < k {
			l = mid + 1
		} else {
			r = mid
		}
	}
	return l
}
