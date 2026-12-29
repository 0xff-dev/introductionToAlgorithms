package leetcode

func minLights(lights []int) int {
	n := len(lights)
	segs := make([][2]int, n)
	index := -1
	for i := range lights {
		if lights[i] > 0 {
			l, r := max(0, i-lights[i]), min(n-1, i+lights[i])
			for ; index >= 0 && segs[index][0] >= l; index-- {
			}
			if index == -1 {
				index++
				segs[index] = [2]int{l, r}
			} else {
				if segs[index][1] >= l {
					segs[index][1] = max(segs[index][1], r)
				} else {
					index++
					segs[index] = [2]int{l, r}
				}
			}
		}
	}

	var ret, start int
	add := func(x int) int {
		if x <= 0 {
			return 0
		}
		a := x / 3
		if x%3 != 0 {
			a++
		}
		return a
	}
	for i := range segs[:index+1] {
		ret += add(segs[i][0] - start)
		start = segs[i][1] + 1
	}
	ret += add(n - start)
	return ret
}
