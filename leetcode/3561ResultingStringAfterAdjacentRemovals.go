package leetcode

func resultingString(s string) string {
	n := len(s)
	if n < 2 {
		return s
	}

	stack := make([]byte, n)
	index := -1

	check := func(a, b byte) bool {
		diff := int(a) - int(b)
		if diff < 0 {
			diff = -diff
		}
		return diff == 1 || diff == 25
	}
	for i := range n {
		if index >= 0 && check(stack[index], s[i]) {
			index--
			continue
		}
		index++
		stack[index] = s[i]
	}
	return string(stack[:index+1])
}
