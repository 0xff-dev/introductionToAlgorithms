package leetcode

import "testing"

func TestLC3695Examples(t *testing.T) {
	for i, test := range []struct {
		nums  []int
		swaps [][]int
		want  int64
	}{
		{
			nums:  []int{1, 2, 3},
			swaps: [][]int{{0, 2}, {1, 2}},
			want:  4,
		},
		{
			nums:  []int{1, 2, 3},
			swaps: [][]int{{1, 2}},
			want:  2,
		},
		{
			nums:  []int{1, 1000000000, 1, 1000000000, 1, 1000000000},
			swaps: [][]int{},
			want:  -2999999997,
		},
	} {
		got := maxAlternatingSum(test.nums, test.swaps)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
