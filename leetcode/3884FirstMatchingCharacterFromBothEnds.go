package leetcode

func firstMatchingIndex(s string) int {
	for i, j := 0, len(s)-1; i <= j; i, j = i+1, j-1 {
		if s[i] == s[j] {
			return i
		}
	}
	return -1
}
