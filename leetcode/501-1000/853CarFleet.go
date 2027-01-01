package leetcode

import "slices"

func carFleet(target int, position []int, speed []int) int {
	n := len(position)

	indies := make([]int, n)
	for i := range n {
		indies[i] = i
	}
	slices.SortFunc(indies, func(a, b int) int {
		if position[a] < position[b] {
			return -1
		}
		if position[a] == position[b] {
			return 0
		}
		return 1
	})

	g := 1

	//cost := (target - position[indies[n-1]]) / speed
	// a/b>=c/d
	prev := indies[n-1]
	for i := n - 2; i >= 0; i-- {
		cmp1 := (target - position[prev]) * speed[indies[i]]
		cmp2 := (target - position[indies[i]]) * speed[prev]
		if cmp2 <= cmp1 {
			continue
		}
		prev = indies[i]
		g++
	}
	return g
}
