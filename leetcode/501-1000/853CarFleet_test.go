package leetcode

import "testing"

type case853 struct {
	target int

	position, speed []int

	want int
}

func TestCarFleet(t *testing.T) {
	cases := []case853{
		{
			12, []int{10, 8, 0, 5, 3}, []int{2, 4, 1, 1, 3}, 3,
		},
		{
			10, []int{3}, []int{3}, 1,
		},
		{
			100, []int{0, 2, 4}, []int{4, 2, 1}, 1,
		},
	}
	for _, c := range cases {
		if got := carFleet(c.target, c.position, c.speed); got != c.want {
			t.Fatalf("expect %d got %d", c.want, got)
		}
	}
}
