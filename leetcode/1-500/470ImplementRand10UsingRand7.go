package leetcode

import "math/rand"

func rand7() int {
	return rand.Intn(7) + 1
}
func rand10() int {
	return rand10From(rand7)
}

func rand10From(draw func() int) int {
	for {
		a := draw()
		b := draw()
		num := (a-1)*7 + b
		if num <= 40 {
			return (num-1)%10 + 1
		}
	}
}
