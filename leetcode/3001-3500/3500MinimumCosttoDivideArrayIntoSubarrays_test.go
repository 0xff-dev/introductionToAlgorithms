package leetcode

import "testing"

func TestLC3500Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		cost []int
		k    int
		want int64
	}{
		{
			nums: []int{3, 1, 4},
			cost: []int{4, 6, 6},
			k:    1,
			want: 110,
		},
		{
			nums: []int{4, 8, 5, 1, 14, 2, 2, 12, 1},
			cost: []int{7, 2, 8, 4, 2, 2, 1, 1, 2},
			k:    7,
			want: 985,
		},
	} {
		got := minimumCost(test.nums, test.cost, test.k)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
