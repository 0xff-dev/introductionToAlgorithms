package leetcode

func minRange(a int, b int, c int) int {
	_max := max(a, b, c)
	_min := min(a, b, c)
	ret := _max - _min

	// 替换最大的
	_max = a + b + c - _max
	ret = min(ret, _max-_min)
	return ret
}
