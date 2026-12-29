package leetcode

func possiblyEquals(s1 string, s2 string) bool {
	m, n := len(s1), len(s2)
	f := make([][][][]int, m+1)
	for i := range f {
		f[i] = make([][][]int, n+1)
		for j := range f[i] {
			f[i][j] = make([][]int, 2)
			for k := range f[i][j] {
				f[i][j][k] = make([]int, 1000)
				for l := range f[i][j][k] {
					f[i][j][k][l] = -1
				}
			}
		}
	}

	var dfs func(i, j, which, rest int) bool
	dfs = func(i, j, which, rest int) bool {
		if f[i][j][which][rest] != -1 {
			return f[i][j][which][rest] == 1
		}

		result := false

		if which == 0 {
			if j == n {
				result = (i == m && rest == 0)
			} else if isLetter(s2[j]) {
				if rest == 0 && i != m && isLetter(s1[i]) {
					if s1[i] == s2[j] {
						result = dfs(i+1, j+1, 0, 0)
					}
				} else {
					if rest >= 1 {
						result = dfs(i, j+1, 0, rest-1)
					} else {
						result = dfs(i, j+1, 1, 1)
					}
				}
			} else {
				x, k := 0, j
				for k < n && isDigit(s2[k]) {
					x = x*10 + int(s2[k]-'0')
					if (rest >= x && dfs(i, k+1, 0, rest-x)) || (rest < x && dfs(i, k+1, 1, x-rest)) {
						result = true
						break
					}
					k++
				}
			}
		} else {
			if i == m {
				result = (j == n && rest == 0)
			} else if isLetter(s1[i]) {
				if rest == 0 && j != n && isLetter(s2[j]) {
					if s1[i] == s2[j] {
						result = dfs(i+1, j+1, 0, 0)
					}
				} else {
					if rest >= 1 {
						result = dfs(i+1, j, 1, rest-1)
					} else {
						result = dfs(i+1, j, 0, 1)
					}
				}
			} else {
				x, k := 0, i
				for k < m && isDigit(s1[k]) {
					x = x*10 + int(s1[k]-'0')
					if (rest >= x && dfs(k+1, j, 1, rest-x)) || (rest < x && dfs(k+1, j, 0, x-rest)) {
						result = true
						break
					}
					k++
				}
			}
		}

		if result {
			f[i][j][which][rest] = 1
		} else {
			f[i][j][which][rest] = 0
		}
		return result
	}

	return dfs(0, 0, 0, 0)
}

func isLetter(c byte) bool {
	return c >= 'a' && c <= 'z'
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
