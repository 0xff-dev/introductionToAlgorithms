package leetcode

func matchReplacement(s string, sub string, mappings [][]byte) bool {
	n := len(s)
	m := len(sub)

	mapping := make(map[byte]map[byte]bool)
	for _, m := range mappings {
		if _, ok := mapping[m[0]]; !ok {
			mapping[m[0]] = make(map[byte]bool)
		}
		mapping[m[0]][m[1]] = true
	}

	// a b c
	// d
	var ok bool
	for i := 0; i < n-m+1; i++ {
		ok = true
		for j := 0; j < m; j++ {
			if sub[j] != s[i+j] && !mapping[sub[j]][s[i+j]] {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}
