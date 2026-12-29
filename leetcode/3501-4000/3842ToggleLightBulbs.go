package leetcode

func toggleLightBulbs(bulbs []int) []int {
	var ret []int
	open := [101]bool{}
	for _, bulb := range bulbs {
		open[bulb] = !open[bulb]
	}
	for i := range 101 {
		if open[i] {
			ret = append(ret, i)
		}
	}
	return ret
}
