package leetcode

func countPyramids(grid [][]int) int {
	var ret int
	// 先按暴力解决了, 找时间改成dp
	m, n := len(grid), len(grid[0])
	top2bot := func(x, y int, down bool) int {
		if grid[x][y] != 1 {
			return 0
		}

		cnt := 0
		move := -1
		if down {
			move = 1
		}

		x += move
		_cmp := 1
		for ; x >= 0 && x < m && grid[x][y] == 1; x, _cmp = x+move, _cmp+1 {
			if y-_cmp < 0 || y+_cmp >= n {
				break
			}

			ok := true
			for col := y - _cmp; col <= y+_cmp; col++ {
				if grid[x][col] != 1 {
					ok = false
					break
				}
			}
			if !ok {
				break
			}
			cnt++
		}
		return cnt
	}
	for i := range m {
		for j := range n {
			if grid[i][j] == 0 {
				continue
			}
			ret += top2bot(i, j, true)
			ret += top2bot(i, j, false)
		}
	}
	return ret
}
