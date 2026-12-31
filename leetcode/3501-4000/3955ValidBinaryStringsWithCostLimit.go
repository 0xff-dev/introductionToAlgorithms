package leetcode

func generateValidStrings(n int, k int) []string {
	var ret []string
	path := make([]byte, n)
	var dfs func(int, int)
	dfs = func(index, cost int) {
		if cost > k {
			return
		}
		if index >= n {
			ret = append(ret, string(path))
			return
		}
		path[index] = '0'
		dfs(index+1, cost)
		if index == 0 || path[index-1] == '0' {
			path[index] = '1'
			dfs(index+1, cost+index)
		}
	}
	dfs(0, 0)
	return ret
}
