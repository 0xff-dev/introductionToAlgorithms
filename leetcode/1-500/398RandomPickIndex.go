package leetcode

import "math/rand/v2"

type Solution398 struct {
	indices map[int][]int
}

func Constructor398(nums []int) Solution398 {
	indices := make(map[int][]int)
	for index, value := range nums {
		indices[value] = append(indices[value], index)
	}
	return Solution398{indices: indices}
}

func (solution *Solution398) Pick(target int) int {
	matches := solution.indices[target]
	return matches[rand.IntN(len(matches))]
}
