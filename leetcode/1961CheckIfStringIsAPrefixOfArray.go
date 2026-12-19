package leetcode

func isPrefixString(s string, words []string) bool {
	start, end := 0, 0
	for _, w := range words {
		if start >= len(s) {
			break
		}
		end = start + len(w)
		if end > len(s) {
			return false
		}
		if w != s[start:end] {
			return false
		}
		start = end
	}
	return start >= len(s)
}
