package leetcode

func canMakeSubsequence3983(s string, t string) bool {
	n, m := len(s), len(t)
	if n > m {
		return false
	}

	// pref[i]: 匹配 s[:i] 时，在 t 中已消耗的字符数（即下一可用下标）；不可达为 m + 1
	pref := make([]int, n+1)
	for i := range pref {
		pref[i] = m + 1
	}
	pref[0] = 0

	j := 0
	for i := 0; i < n; i++ {
		for j < m && t[j] != s[i] {
			j++
		}
		if j == m {
			break
		}
		pref[i+1] = j + 1
		j++
	}

	// 无需修改，s 已经是 t 的子序列
	if pref[n] <= m {
		return true
	}

	// suff[i]: 匹配 s[i:] 时，s[i] 在 t 中可匹配的最晚下标；不可达为 -1
	suff := make([]int, n+1)
	for i := range suff {
		suff[i] = -1
	}
	suff[n] = m

	j = m - 1
	for i := n - 1; i >= 0; i-- {
		for j >= 0 && t[j] != s[i] {
			j--
		}
		if j < 0 {
			break
		}
		suff[i] = j
		j--
	}

	// 枚举修改 s[k]：存在下标 p 使 pref[k] <= p < suff[k+1]
	for k := 0; k < n; k++ {
		if pref[k] <= m && suff[k+1] != -1 && pref[k] < suff[k+1] {
			return true
		}
	}

	return false
}
